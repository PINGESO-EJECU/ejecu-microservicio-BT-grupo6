package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"testing/fstest"
)

// destinoFalso responde con el nombre del servicio, la ruta recibida y el X-Request-Id que llegó.
func destinoFalso(t *testing.T, nombre string) *url.URL {
	t.Helper()
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, _ := r.Cookie("sesion")
		valorCookie := ""
		if cookie != nil {
			valorCookie = cookie.Value
		}
		w.Header().Set("X-Recibido", r.Header.Get(cabeceraIDPeticion))
		io.WriteString(w, nombre+" "+r.URL.RequestURI()+" cookie="+valorCookie)
	}))
	t.Cleanup(servidor.Close)
	destino, _ := url.Parse(servidor.URL)
	return destino
}

func gatewayDePrueba(t *testing.T) http.Handler {
	t.Helper()
	servicios := []servicio{
		{prefijo: "catalogo", destino: destinoFalso(t, "catalogo")},
		{prefijo: "productos", destino: destinoFalso(t, "productos")},
	}
	web := fstest.MapFS{
		"index.html":      {Data: []byte("<!doctype html>app")},
		"assets/app-1.js": {Data: []byte("js")},
	}
	return crearRutas(destinoFalso(t, "backend"), servicios, web)
}

func pedir(t *testing.T, manejador http.Handler, peticion *http.Request) (*http.Response, string) {
	t.Helper()
	grabadora := httptest.NewRecorder()
	manejador.ServeHTTP(grabadora, peticion)
	respuesta := grabadora.Result()
	cuerpo, _ := io.ReadAll(respuesta.Body)
	return respuesta, string(cuerpo)
}

func TestEnrutaCadaPrefijoASuServicioSinElPrefijo(t *testing.T) {
	gateway := gatewayDePrueba(t)
	casos := map[string]string{
		// Catálogo y Productos publican /api/categorias: el prefijo los distingue.
		"/catalogo/api/categorias?pagina=2": "catalogo /api/categorias?pagina=2",
		"/productos/api/categorias":         "productos /api/categorias",
		"/api/sesiones/actual":              "backend /api/sesiones/actual",
	}
	for ruta, esperado := range casos {
		t.Run(ruta, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, ruta, nil)
			peticion.AddCookie(&http.Cookie{Name: "sesion", Value: "token"})
			respuesta, cuerpo := pedir(t, gateway, peticion)
			if respuesta.StatusCode != http.StatusOK || cuerpo != esperado+" cookie=token" {
				t.Fatalf("se esperaba %q con la cookie, llegó %d %q", esperado, respuesta.StatusCode, cuerpo)
			}
			if respuesta.Header.Get("X-Content-Type-Options") != "nosniff" {
				t.Fatal("faltan las cabeceras de seguridad en la respuesta reenviada")
			}
		})
	}
}

func TestLasRutasDeLaWebNoSeReenvian(t *testing.T) {
	gateway := gatewayDePrueba(t)
	// /catalogo es una ruta del router de React; solo /catalogo/api/ va al servicio.
	for _, ruta := range []string{"/catalogo", "/catalogo/productos/7", "/desconocido/api/x"} {
		respuesta, cuerpo := pedir(t, gateway, httptest.NewRequest(http.MethodGet, ruta, nil))
		if respuesta.StatusCode != http.StatusOK || !strings.Contains(cuerpo, "app") {
			t.Fatalf("%s debía servir index.html, llegó %d %q", ruta, respuesta.StatusCode, cuerpo)
		}
	}
}

func TestAsignaXRequestIdSiNoVieneOEsInvalido(t *testing.T) {
	gateway := gatewayDePrueba(t)

	for nombre, recibido := range map[string]string{"sin cabecera": "", "inválido": "a b\nlog falso"} {
		t.Run(nombre, func(t *testing.T) {
			peticion := httptest.NewRequest(http.MethodGet, "/catalogo/api/estado", nil)
			if recibido != "" {
				peticion.Header.Set(cabeceraIDPeticion, recibido)
			}
			respuesta, _ := pedir(t, gateway, peticion)
			id := respuesta.Header.Get(cabeceraIDPeticion)
			if len(id) != 32 || respuesta.Header.Get("X-Recibido") != id {
				t.Fatalf("el servicio y el navegador debían recibir el mismo id nuevo: %q / %q", respuesta.Header.Get("X-Recibido"), id)
			}
		})
	}

	peticion := httptest.NewRequest(http.MethodGet, "/catalogo/api/estado", nil)
	peticion.Header.Set(cabeceraIDPeticion, "id-del-cliente-1")
	respuesta, _ := pedir(t, gateway, peticion)
	if respuesta.Header.Get("X-Recibido") != "id-del-cliente-1" || respuesta.Header.Get(cabeceraIDPeticion) != "id-del-cliente-1" {
		t.Fatal("un id válido debía propagarse sin cambios")
	}
}

func TestServicioCaidoResponde502ConProblemJSON(t *testing.T) {
	caido := httptest.NewServer(http.NotFoundHandler())
	destino, _ := url.Parse(caido.URL)
	caido.Close()

	gateway := crearRutas(destinoFalso(t, "backend"), []servicio{{prefijo: "stock", destino: destino}}, fstest.MapFS{})
	respuesta, cuerpo := pedir(t, gateway, httptest.NewRequest(http.MethodGet, "/stock/api/v1/stock", nil))
	if respuesta.StatusCode != http.StatusBadGateway || respuesta.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("se esperaba 502 problem+json, llegó %d %s", respuesta.StatusCode, respuesta.Header.Get("Content-Type"))
	}
	if !strings.Contains(cuerpo, "stock") || respuesta.Header.Get(cabeceraIDPeticion) == "" {
		t.Fatalf("el error debe nombrar el servicio y llevar X-Request-Id: %q", cuerpo)
	}
}

func TestLeerServicios(t *testing.T) {
	servicios, err := leerServicios(" identidad=http://identidad:8080 , catalogo=https://catalogo.test,")
	if err != nil || len(servicios) != 2 || servicios[0].prefijo != "identidad" || servicios[1].destino.Host != "catalogo.test" {
		t.Fatalf("lectura inesperada: %+v (%v)", servicios, err)
	}
	if vacios, err := leerServicios(""); err != nil || len(vacios) != 0 {
		t.Fatalf("SERVICIOS vacío debe ser válido: %v", err)
	}

	invalidos := map[string]string{
		"sin igual":        "catalogo",
		"mayúsculas":       "Catalogo=http://c:8080",
		"reservado":        "api=http://c:8080",
		"repetido":         "a=http://a:1,a=http://b:1",
		"esquema":          "a=ftp://a",
		"sin host":         "a=http://",
		"con credenciales": "a=http://u:p@a:1",
		"con consulta":     "a=http://a:1?x=1",
	}
	for nombre, valor := range invalidos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := leerServicios(valor); err == nil {
				t.Fatalf("%q debía rechazarse", valor)
			}
		})
	}
}
