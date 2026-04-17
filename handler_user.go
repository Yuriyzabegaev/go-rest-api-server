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

func (cfg *apiConfig) requireAuthorizedUser(w http.ResponseWriter, r *http.Request) (uuid.UUID, error) {
	jwtToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return uuid.UUID{}, err
	}
	user_id, err := auth.ValidateJWT(jwtToken, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token")
		return uuid.UUID{}, err
	}
	return user_id, nil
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
		respondWithError(w, http.StatusInternalServerError, "Something went wrong.")
	}

	user, err := cfg.db.CreateUser(
		r.Context(),
		database.CreateUserParams{Email: params.Email, HashedPassword: hashedPassword},
	)
	if err != nil {
		respondWithError(w, http.StatusConflict, "Failed to create user.")
		return
	}

	respondWithJSON(w, http.StatusCreated, User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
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
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	isPasswordCorrect, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if !isPasswordCorrect || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password")
		return
	}

	jwtToken, err := makeJwtDefaultDuration(user.ID, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	refreshToken := auth.MakeRefreshToken()
	refreshTokenDuration, err := time.ParseDuration(fmt.Sprintf("%ds", 60*DAY))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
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
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		ID:           user.ID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
		Email:        user.Email,
		Token:        jwtToken,
		RefreshToken: refreshTokenValue.Token,
		IsChirpyRed:  user.IsChirpyRed,
	})
}

func (cfg *apiConfig) handlerRefreshToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenFromRequest, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad Authorization token")
		return
	}

	refreshToken, err := cfg.db.GetRefreshToken(r.Context(), refreshTokenFromRequest)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad Authorization token")
		return
	}
	if time.Now().After(refreshToken.ExpiresAt) {
		respondWithError(w, http.StatusUnauthorized, "Refresh token expired")
		return
	}
	if refreshToken.RevokedAt.Valid {
		respondWithError(w, http.StatusUnauthorized, "Refresh token was revoked")
		return
	}

	jwtToken, err := makeJwtDefaultDuration(refreshToken.UserID, cfg.jwlSecret)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}

	respondWithJSON(w, http.StatusOK, struct {
		Token string `json:"token"`
	}{
		Token: jwtToken,
	})
}

func (cfg *apiConfig) handlerRevokeToken(w http.ResponseWriter, r *http.Request) {
	refreshTokenFromRequest, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad Authorization token")
		return
	}

	_, err = cfg.db.RevokeRefreshToken(r.Context(), refreshTokenFromRequest)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Bad Authorization token")
		return
	}

	respondWithJSON(w, http.StatusNoContent, struct{}{})
}

func (cfg *apiConfig) handlerUpdateUser(w http.ResponseWriter, r *http.Request) {
	user_id, err := cfg.requireAuthorizedUser(w, r)
	if err != nil {
		return
	}

	params := struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}

	hashedPassword, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong.")
	}

	user, err := cfg.db.UpdateUser(
		r.Context(),
		database.UpdateUserParams{ID: user_id, Email: params.Email, HashedPassword: hashedPassword},
	)
	if err != nil {
		respondWithError(w, http.StatusConflict, "Failed to update user.")
		return
	}

	respondWithJSON(w, http.StatusOK, User{
		ID:          user.ID,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
		Email:       user.Email,
		IsChirpyRed: user.IsChirpyRed,
	})
}
