package main

import (
	"net/http"
	"slices"

	"github.com/google/uuid"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	user_id, err := cfg.requireAuthorizedUser(w, r)
	if err != nil {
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
		respondWithError(w, http.StatusExpectationFailed, err.Error())
		return
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), database.CreateChirpParams{
		Body:   validatedChirpBody,
		UserID: user_id,
	})
	if err != nil {
		respondWithError(w, http.StatusConflict, "Failed to create chirp.")
		return
	}

	respondWithJSON(w, http.StatusCreated, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}

func (cfg *apiConfig) handlerListChiprs(w http.ResponseWriter, r *http.Request) {
	authorIdFromRequest := r.URL.Query().Get("author_id")
	authorId := uuid.NullUUID{Valid: false}
	if authorIdFromRequest != "" {
		id, err := uuid.Parse(authorIdFromRequest)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Bad author_id")
			return
		}
		authorId.UUID = id
		authorId.Valid = true
	}

	chirps, err := cfg.db.ListChirps(r.Context(), authorId)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Something went wrong.")
		return
	}

	// Sorting
	sortFromRequest := r.URL.Query().Get("sort")
	if sortFromRequest == "desc" {
		slices.Reverse(chirps)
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

	respondWithJSON(w, http.StatusOK, chirpsListed)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirp_uuid, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Bad chirp UUID.")
		return
	}
	chirp, err := cfg.db.GetChirpById(r.Context(), chirp_uuid)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found with this UUID.")
		return
	}

	respondWithJSON(w, http.StatusOK, Chirp{
		ID:        chirp.ID,
		CreatedAt: chirp.CreatedAt,
		UpdatedAt: chirp.UpdatedAt,
		Body:      chirp.Body,
		UserId:    chirp.UserID,
	})
}

func (cfg *apiConfig) handlerDeleteChirp(w http.ResponseWriter, r *http.Request) {
	userId, err := cfg.requireAuthorizedUser(w, r)
	if err != nil {
		return
	}

	chirpId, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Bad chirp UUID.")
		return
	}

	chirp, err := cfg.db.GetChirpById(r.Context(), chirpId)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found with this UUID.")
		return
	}
	if chirp.UserID != userId {
		respondWithError(w, http.StatusForbidden, "Unauthorized")
		return
	}

	_, err = cfg.db.DeleteChirpById(r.Context(), database.DeleteChirpByIdParams{ID: chirpId, UserID: userId})
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Chirp not found with this UUID.")
		return
	}

	respondWithJSON(w, http.StatusNoContent, nil)
}
