package main

import (
	"log"
	"net/http"
	"os"
)

func (cfg *apiConfig) handlerReset(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("PLATFORM") != ENV_PLATFORM_DEV {
		respondWithError(w, STATUS_ERROR_FORBIDDEN, "")
		return
	}

	cfg.fileserverHits.Store(0)
	if err := cfg.db.DeleteAllUsers(r.Context()); err != nil {
		log.Printf("%v", err)
		respondWithError(w, STATUS_ERROR_500, "Failed to remove users.")
	}

	w.WriteHeader(STATUS_SUCCESS_200)
	w.Write([]byte("200 OK"))
}
