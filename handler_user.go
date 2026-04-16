package main

import (
	"net/http"
)

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	params := struct {
		Email string `json:"email"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, STATUS_ERROR_CONFLICT, "Failed to create user.")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_CREATED, User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
	})
}
