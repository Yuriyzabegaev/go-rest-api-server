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
}

type User struct {
	ID           uuid.UUID `json:"id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Email        string    `json:"email"`
	Token        string    `json:"token"`
	RefreshToken string    `json:"refresh_token"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserId    uuid.UUID `json:"user_id"`
}

const STATUS_SUCCESS_200 = 200
const STATUS_SUCCESS_CREATED = 201
const STATUS_SUCCESS_NO_CONTENT = 204
const STATUS_ERROR_400 = 400
const STATUS_ERROR_UNAUTHORIZED = 401
const STATUS_ERROR_FORBIDDEN = 403
const STATUS_ERROR_NOT_FOUND = 404
const STATUS_ERROR_CONFLICT = 409
const STATUS_ERROR_500 = 500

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
		log.Fatalln("Could not fetch JWL secret from environemnt.")
	}

	apiCfg := apiConfig{
		db:        database.New(db),
		jwlSecret: jwlSecret,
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
	serveMux.HandleFunc("POST /api/login", apiCfg.handlerLogIn)
	serveMux.HandleFunc("POST /api/refresh", apiCfg.handlerRefreshToken)
	serveMux.HandleFunc("POST /api/revoke", apiCfg.handlerRevokeToken)

	serveMux.HandleFunc("POST /api/chirps", apiCfg.handlerCreateChirp)
	serveMux.HandleFunc("GET /api/chirps", apiCfg.handlerListChiprs)
	serveMux.HandleFunc("GET /api/chirps/{id}", apiCfg.handlerGetChirp)

	server := http.Server{
		Addr:    addr,
		Handler: serveMux,
	}
	log.Printf("Server listening on http://localhost%s", addr)
	log.Fatal(server.ListenAndServe())
}
