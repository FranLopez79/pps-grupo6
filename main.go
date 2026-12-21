package main

import (
	"fmt"
	"log"
	"log/slog" // Importamos el paquete slog para logs estructurado
	"net/http"
	"os"
	"time"
)

func handler(w http.ResponseWriter, r *http.Request) {
	slog.Info("Petición procesada correctamente",
		"method", r.Method,
		"path", r.URL.Path,
		"remote_addr", r.RemoteAddr,
	)
	_, _ = fmt.Fprintln(w, "Hola grupo 6")
}

// Función para simular un error crítico en la aplicación
func errorHandler(w http.ResponseWriter, r *http.Request) {
	slog.Error("Error crítico simulado en la aplicación",
		"status", http.StatusInternalServerError,
		"method", r.Method,
		"path", r.URL.Path,
		"remote_addr", r.RemoteAddr,
	)
	http.Error(w, "Error interno del servidor (Simulación)", http.StatusInternalServerError)
}

func main() {
	// Inicializamos el logger en formato JSON hacia la salida estándar
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)
	mux.HandleFunc("/health", handler)
	// Endpoint para simular un error crítico
	mux.HandleFunc("/error", errorHandler)

	srv := &http.Server{
		Addr:              ":9090",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("Servidor HTTP iniciado", "addr", srv.Addr)

	if err := srv.ListenAndServe(); err != nil {
		slog.Error("El servidor se ha parado por un error", "error", err)
		os.Exit(1)
	}

	log.Fatal(srv.ListenAndServe())
}
