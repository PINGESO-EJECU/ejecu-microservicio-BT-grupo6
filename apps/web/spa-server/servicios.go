package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// cabeceraIDPeticion correlaciona una petición entre el gateway y los servicios (DAS, observabilidad).
const cabeceraIDPeticion = "X-Request-Id"

var (
	// Mismo criterio que el backend: solo caracteres seguros y largo acotado, para que un id
	// recibido no pueda inyectar texto en los logs.
	idPeticionValido = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	prefijoValido    = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	// Rutas que ya usa el propio servidor web.
	prefijosReservados = map[string]bool{"api": true, "assets": true, "healthz": true}
)

// servicio es un backend que la app compuesta alcanza en /<prefijo>/api/.
type servicio struct {
	prefijo string
	destino *url.URL
}

// leerServicios interpreta SERVICIOS, por ejemplo
// "identidad=http://identidad:8080,catalogo=http://catalogo:8080". Vacío es válido.
func leerServicios(valor string) ([]servicio, error) {
	var servicios []servicio
	vistos := map[string]bool{}
	for _, entrada := range strings.Split(valor, ",") {
		entrada = strings.TrimSpace(entrada)
		if entrada == "" {
			continue
		}
		prefijo, destino, ok := strings.Cut(entrada, "=")
		prefijo = strings.TrimSpace(prefijo)
		if !ok {
			return nil, fmt.Errorf("SERVICIOS: %q no tiene la forma prefijo=url", entrada)
		}
		if !prefijoValido.MatchString(prefijo) {
			return nil, fmt.Errorf("SERVICIOS: el prefijo %q debe usar minúsculas, números o guiones y empezar con letra", prefijo)
		}
		if prefijosReservados[prefijo] {
			return nil, fmt.Errorf("SERVICIOS: el prefijo %q está reservado por el servidor web", prefijo)
		}
		if vistos[prefijo] {
			return nil, fmt.Errorf("SERVICIOS: el prefijo %q está repetido", prefijo)
		}
		direccion, err := validarDestino(strings.TrimSpace(destino))
		if err != nil {
			return nil, fmt.Errorf("SERVICIOS: %s: %w", prefijo, err)
		}
		vistos[prefijo] = true
		servicios = append(servicios, servicio{prefijo: prefijo, destino: direccion})
	}
	return servicios, nil
}

func validarDestino(valor string) (*url.URL, error) {
	direccion, err := url.Parse(valor)
	if err != nil || (direccion.Scheme != "http" && direccion.Scheme != "https") || direccion.Host == "" {
		return nil, errors.New("se esperaba una URL http(s)://host[:puerto]")
	}
	if direccion.RawQuery != "" || direccion.Fragment != "" || direccion.User != nil {
		return nil, errors.New("la URL no puede llevar consulta, fragmento ni credenciales")
	}
	return direccion, nil
}

func nombres(servicios []servicio) []string {
	lista := make([]string, 0, len(servicios))
	for _, s := range servicios {
		lista = append(lista, s.prefijo)
	}
	return lista
}

// crearProxy reenvía al destino con el mismo origen para el navegador: la cookie de sesión
// llega a cada servicio sin CORS. Asigna X-Request-Id si no viene y registra cada petición.
func crearProxy(nombre string, destino *url.URL) http.Handler {
	transporte := http.DefaultTransport.(*http.Transport).Clone()
	transporte.ResponseHeaderTimeout = 5 * time.Second

	proxy := &httputil.ReverseProxy{
		Transport: transporte,
		Rewrite: func(peticion *httputil.ProxyRequest) {
			peticion.SetURL(destino)
			peticion.SetXForwarded()
			peticion.Out.Header.Set(cabeceraIDPeticion, peticion.In.Header.Get(cabeceraIDPeticion))
		},
		ModifyResponse: func(respuesta *http.Response) error {
			agregarCabeceras(respuesta.Header)
			respuesta.Header.Set(cabeceraIDPeticion, respuesta.Request.Header.Get(cabeceraIDPeticion))
			return nil
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.ErrorContext(r.Context(), "el servicio no respondió",
				"destino", nombre, "request_id", r.Header.Get(cabeceraIDPeticion), "error", err.Error())
			agregarCabeceras(w.Header())
			w.Header().Set(cabeceraIDPeticion, r.Header.Get(cabeceraIDPeticion))
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprintf(w, `{"title":"Bad Gateway","status":502,"detail":"El servicio %s no respondió"}`, nombre)
		},
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		id := r.Header.Get(cabeceraIDPeticion)
		if !idPeticionValido.MatchString(id) {
			id = nuevoIDPeticion()
		}
		r.Header.Set(cabeceraIDPeticion, id)

		registro := &respuestaRegistrada{ResponseWriter: w, estado: http.StatusOK}
		proxy.ServeHTTP(registro, r)

		// Sin consulta, cabeceras ni cuerpo: ahí viajan tokens y claves.
		slog.Info("petición reenviada",
			"destino", nombre,
			"request_id", id,
			"metodo", r.Method,
			"ruta", r.URL.Path,
			"estado", registro.estado,
			"duracion_ms", float64(time.Since(inicio).Microseconds())/1000,
		)
	})
}

func nuevoIDPeticion() string {
	var bytes [16]byte
	_, _ = rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}

// respuestaRegistrada recuerda el estado HTTP para el log.
type respuestaRegistrada struct {
	http.ResponseWriter
	estado     int
	escribioYa bool
}

func (r *respuestaRegistrada) WriteHeader(estado int) {
	if !r.escribioYa {
		r.estado = estado
		r.escribioYa = true
	}
	r.ResponseWriter.WriteHeader(estado)
}

func (r *respuestaRegistrada) Write(datos []byte) (int, error) {
	r.escribioYa = true
	return r.ResponseWriter.Write(datos)
}

// Unwrap permite a http.ResponseController llegar al ResponseWriter original (Flush, etc.).
func (r *respuestaRegistrada) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
