package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

const STATUS_SUCCESS = 200

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalln("Could not connect to database.")
	}

	const port = "8080"
	const addr = ":" + port
	serveMux := http.NewServeMux()

	apiCfg := apiConfig{
		dbQueries: database.New(db),
	}

	serveMux.Handle(
		"/app/",
		apiCfg.middlewareMetricsInc(
			http.StripPrefix("/app", http.FileServer(http.Dir("."))),
		),
	)


	serveMux.HandleFunc("GET /admin/metrics", apiCfg.accessFileserverHits)
	serveMux.HandleFunc("POST /admin/reset", apiCfg.resetFileserverHits)

	serveMux.HandleFunc("GET /api/healthz", handlerHealthz)
	serveMux.HandleFunc("POST /api/validate_chirp", validateChirp)

	serveMux.HandleFunc("POST /api/users", handlerCreateUser)

	server := http.Server{
		Addr:    ":8080",
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
