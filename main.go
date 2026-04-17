package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/yuriyzabegaev/go_server/internal/database"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	jwlSecret      string
	polkaKey       string
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
	IsChirpyRed  bool      `json:"is_chirpy_red"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserId    uuid.UUID `json:"user_id"`
}

const ENV_PLATFORM_DEV = "dev"

func main() {
	godotenv.Load()

	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalln("Could not connect to database.")
	}

	jwlSecret := os.Getenv("JWL_SECRET")
	if jwlSecret == "" {
		log.Fatalln("Could not fetch JWL_SECRET from environemnt.")
	}

	polkaKey := os.Getenv("POLKA_KEY")
	if polkaKey == "" {
		log.Fatalln("Could not fetch POLKA_KEY from environemnt.")
	}

	apiCfg := apiConfig{
		db:        database.New(db),
		jwlSecret: jwlSecret,
		polkaKey:  polkaKey,
	}

	const port = "8080"
	const addr = ":" + port
	serveMux := http.NewServeMux()

	serveMux.Handle(
		"/app/",
		apiCfg.middlewareMetricsInc(
			http.StripPrefix("/app", http.FileServer(http.Dir("."))),
		),
	)

	serveMux.HandleFunc("GET /admin/metrics", apiCfg.accessFileserverHits)
	serveMux.HandleFunc("POST /admin/reset", apiCfg.handlerReset)

	serveMux.HandleFunc("GET /api/healthz", handlerHealthz)

	serveMux.HandleFunc("POST /api/users", apiCfg.handlerCreateUser)
	serveMux.HandleFunc("PUT /api/users", apiCfg.handlerUpdateUser)
	serveMux.HandleFunc("POST /api/login", apiCfg.handlerLogIn)
	serveMux.HandleFunc("POST /api/refresh", apiCfg.handlerRefreshToken)
	serveMux.HandleFunc("POST /api/revoke", apiCfg.handlerRevokeToken)

	serveMux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirp)
	serveMux.HandleFunc("GET /api/chirps", apiCfg.handlerListChiprs)
	serveMux.HandleFunc("GET /api/chirps/{id}", apiCfg.handlerGetChirp)
	serveMux.HandleFunc("DELETE /api/chirps/{id}", apiCfg.handlerDeleteChirp)

	serveMux.HandleFunc("POST /api/polka/webhooks", apiCfg.handlerPolkaEvent)

	server := http.Server{
		Addr:    addr,
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
