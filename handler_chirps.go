package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/yuriyzabegaev/go_server/internal/auth"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	jwtToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Invalid token")
		return
	}
	user_id, err := auth.ValidateJWT(jwtToken, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, err.Error())
		return
	}

	params := struct {
		Body string `json:"body"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}

	validatedChirpBody, err := validateChirp(params.Body)
	if err != nil {
		respondWithError(w, STATUS_ERROR_400, err.Error())
		return
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   validatedChirpBody,
		UserID: user_id,
	})
	if err != nil {
		respondWithError(w, STATUS_ERROR_CONFLICT, "Failed to create chirp.")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_CREATED, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}

func (cfg *apiConfig) handlerListChiprs(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.db.ListChirps(r.Context())
	if err != nil {
		respondWithError(w, STATUS_ERROR_400, "Something went wrong.")
		return
	}

	chirpsListed := make([]Chirp, len(chirps))
	for i, chirp := range chirps {
		chirpsListed[i] = Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserId:    chirp.UserID,
		}
	}

	respondWithJSON(w, STATUS_SUCCESS_200, chirpsListed)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirp_uuid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, STATUS_ERROR_400, "Bad chirp UUID.")
		return
	}
	chirp, err := cfg.db.GetChirpById(r.Context(), chirp_uuid)
	if err != nil {
		respondWithError(w, STATUS_ERROR_NOT_FOUND, "Chirp not found with this UUID.")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_200, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}
