package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/yuriyzabegaev/go_server/internal/auth"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

const HOUR = 60 * 60
const DAY = 24 * HOUR

func makeJwtDefaultDuration(userID uuid.UUID, tokenSecret string) (string, error) {
	accessTokenDuration, err := time.ParseDuration(fmt.Sprintf("%ds", HOUR))
	if err != nil {
		return "", err
	}
	return auth.MakeJWT(
		userID,
		tokenSecret,
		accessTokenDuration,
	)
}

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
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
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

	jwtToken, err := makeJwtDefaultDuration(user.ID, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}

	refreshToken := auth.MakeRefreshToken()
	refreshTokenDuration, err := time.ParseDuration(fmt.Sprintf("%ds", 60*DAY))
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}
	refreshTokenValue, err := cfg.db.CreateRefreshToken(
		r.Context(),
		database.CreateRefreshTokenParams{
			Token:     refreshToken,
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(refreshTokenDuration),
		},
	)
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_200, User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        jwtToken,
		RefreshToken: refreshTokenValue.Token,
	})
}

func (cfg *apiConfig) handlerRefreshToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenFromRequest, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Bad Authorization token")
		return
	}

	refreshToken, err := cfg.db.GetRefreshToken(r.Context(), refreshTokenFromRequest)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Bad Authorization token")
		return
	}
	if time.Now().After(refreshToken.ExpiresAt) {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Refresh token expired")
		return
	}
	if refreshToken.RevokedAt.Valid {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Refresh token was revoked")
		return
	}

	jwtToken, err := makeJwtDefaultDuration(refreshToken.UserID, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, STATUS_ERROR_500, "Something went wrong")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_200, struct {
		Token string `json:"token"`
	}{
		Token: jwtToken,
	})
}

func (cfg *apiConfig) handlerRevokeToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenFromRequest, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Bad Authorization token")
		return
	}

	_, err = cfg.db.RevokeRefreshToken(r.Context(), refreshTokenFromRequest)
	if err != nil {
		respondWithError(w, STATUS_ERROR_UNAUTHORIZED, "Bad Authorization token")
		return
	}

	respondWithJSON(w, STATUS_SUCCESS_NO_CONTENT, struct{}{})
}
