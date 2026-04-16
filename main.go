package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
)

const STATUS_SUCCESS = 200

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Store(cfg.fileserverHits.Add(1))
		log.Printf("New value: %d", cfg.fileserverHits.Load())
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) accessFileserverHits(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(STATUS_SUCCESS)
	fmt.Fprintf(w, "Hits: %d", cfg.fileserverHits.Load())
}

func (cfg *apiConfig) reserFileserverHits(w http.ResponseWriter, r *http.Request) {
	cfg.fileserverHits.Store(0)
	w.WriteHeader(STATUS_SUCCESS)
	w.Write([]byte("200 OK"))
}

func main() {
	const port = "8080"
	const addr = ":" + port
	serveMux := http.NewServeMux()
	apiCfg := apiConfig{}

	serveMux.Handle(
		"/app/",
		apiCfg.middlewareMetricsInc(
			http.StripPrefix("/app", http.FileServer(http.Dir("."))),
		),
	)

	serveMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(STATUS_SUCCESS)
		w.Write([]byte("200 OK"))
	})

	serveMux.HandleFunc("/metrics", apiCfg.accessFileserverHits)
	serveMux.HandleFunc("/reset", apiCfg.reserFileserverHits)

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
