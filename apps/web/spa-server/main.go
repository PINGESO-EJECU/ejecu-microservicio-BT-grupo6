package main

import (
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"time"
)

// Carpeta donde el Dockerfile copia la web ya construida
const carpetaWeb = "/srv"

func main() {
	configurarLogger()
	backend := leerBackend()
	servicios, err := leerServicios(os.Getenv("SERVICIOS"))
	if err != nil {
		terminarConError(err.Error())
	}

	servidor := &http.Server{
		Addr:              ":8080",
		Handler:           crearRutas(backend, servicios, os.DirFS(carpetaWeb)),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("servidor web iniciado", "puerto", "8080", "backend", backend.String(), "servicios", nombres(servicios))
	err = servidor.ListenAndServe()
	terminarConError(err.Error())
}

// crearRutas arma el único origen que ve el navegador: la web, /api del backend propio y
// /<servicio>/api de cada servicio declarado en SERVICIOS.
func crearRutas(backend *url.URL, servicios []servicio, web fs.FS) http.Handler {
	rutas := http.NewServeMux()
	rutas.HandleFunc("GET /healthz", responderVivo)
	rutas.Handle("/api/", crearProxy("backend", backend))
	for _, s := range servicios {
		// El servicio recibe la ruta sin el prefijo: /catalogo/api/x llega como /api/x.
		rutas.Handle("/"+s.prefijo+"/api/", http.StripPrefix("/"+s.prefijo, crearProxy(s.prefijo, s.destino)))
	}
	rutas.Handle("/", servirWeb(web))
	return rutas
}

func configurarLogger() {
	manejador := slog.NewJSONHandler(os.Stdout, nil)
	logger := slog.New(manejador).With("servicio", "base-tecnica-grupo6-web")
	slog.SetDefault(logger)
}

func leerBackend() *url.URL {
	urlBackend := os.Getenv("BACKEND_URL")
	if urlBackend == "" {
		terminarConError("falta la variable de entorno obligatoria BACKEND_URL")
	}

	direccion, err := validarDestino(urlBackend)
	if err != nil {
		terminarConError("BACKEND_URL: " + err.Error())
	}
	return direccion
}

func responderVivo(w http.ResponseWriter, r *http.Request) {
	agregarCabeceras(w.Header())
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"estado":"ok"}`))
}

// Si la ruta no es un archivo, devuelve index.html para que la resuelva el router de React
func servirWeb(archivos fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		agregarCabeceras(w.Header())

		ruta := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if !esArchivo(archivos, ruta) {
			ruta = "index.html"
		}

		// Vite les pone un hash en el nombre a los archivos de assets/, así que nunca cambian
		if strings.HasPrefix(ruta, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}

		http.ServeFileFS(w, r, archivos, ruta)
	}
}

func esArchivo(archivos fs.FS, ruta string) bool {
	informacion, err := fs.Stat(archivos, ruta)
	return err == nil && !informacion.IsDir()
}

// Cabeceras de seguridad que pide el DAS (sección 4)
func agregarCabeceras(cabeceras http.Header) {
	cabeceras.Set("X-Content-Type-Options", "nosniff")
	cabeceras.Set("Referrer-Policy", "strict-origin-when-cross-origin")
}

func terminarConError(mensaje string) {
	slog.Error("el servidor web terminó con error", "error", mensaje)
	os.Exit(1)
}
