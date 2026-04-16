package main

import (
	"log"
	"net/http"
)

const STATUS_SUCCESS = 200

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

	serveMux.HandleFunc("GET /api/healthz", handlerHealthz)

	serveMux.HandleFunc("GET /admin/metrics", apiCfg.accessFileserverHits)
	serveMux.HandleFunc("POST /admin/reset", apiCfg.resetFileserverHits)

	serveMux.HandleFunc("POST /api/validate_chirp", validateChirp)

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
