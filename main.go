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
	serveMux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))

	serveMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(STATUS_SUCCESS)
		w.Write([]byte("200 OK"))
	})

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
