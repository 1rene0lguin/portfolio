package main

import (
	"log"
	"net/http"
	"os"
	"time"
)

const (
	defaultPort = "3000"
	envPortKey  = "PORT"
	webDir      = "./web"
)

func main() {
	port := os.Getenv(envPortKey)
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir(webDir))
	mux.Handle("/", noCacheHTML(fileServer))

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("portfolio server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

// noCacheHTML evita que el navegador cachee index.html y projects.json,
// para que al editar projects.json y redeployar, el contenido se vea
// actualizado de inmediato en vez de servir una copia vieja del navegador.
func noCacheHTML(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, must-revalidate")
		h.ServeHTTP(w, r)
	})
}
