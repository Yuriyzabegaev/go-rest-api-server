package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/yuriyzabegaev/go_server/internal/auth"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

const HOUR = 60 * 60

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	params := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong.")
	}

	user, err := cfg.db.CreateUser(
		r.Context(),
		database.CreateUserParams{Email: params.Email, HashedPassword: hashedPassword},
	)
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

func (cfg *apiConfig) handlerLogIn(w http.ResponseWriter, r *http.Request) {
	params := struct {
		Email            string `json:"email"`
		Password         string `json:"password"`
		ExpiresInSeconds int    `json:"expires_in_seconds"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}
	if params.ExpiresInSeconds == 0 || params.ExpiresInSeconds > HOUR {
		params.ExpiresInSeconds = HOUR
	}

	user, err := cfg.db.GetUserByEmail(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Incorrect email or password")
		return
	}

	isPasswordCorrect, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !isPasswordCorrect || err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Incorrect email or password")
		return
	}

	duration, err := time.ParseDuration(fmt.Sprintf("%ds", params.ExpiresInSeconds))
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}
	jwtToken, err := auth.MakeJWT(
		user.ID,
		cfg.jwlSecret,
		duration,
	)
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_200, User{
		ID:        user.ID,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Email:     user.Email,
		Token:     jwtToken,
	})
}
