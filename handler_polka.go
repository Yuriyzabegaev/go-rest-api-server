package main

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/yuriyzabegaev/go_server/internal/auth"
	"github.com/yuriyzabegaev/go_server/internal/database"
)

type PolkaEvent struct {
	Event string `json:"event"`
	Data  struct {
		UserID string `json:"user_id"`
	}
}

func (cfg *apiConfig) handlerPolkaEvent(w http.ResponseWriter, r *http.Request) {
	params := PolkaEvent{}

	if decodeJsonRequest(w, r, &params) != nil {
		return
	}

	switch params.Event {
	case "user.upgraded":
		cfg.upgradeUserChirpyRed(&params, w, r)
	default:
		respondWithJSON(w, http.StatusNoContent, nil)
	}
}

func (cfg *apiConfig) upgradeUserChirpyRed(polkaEvent *PolkaEvent, w http.ResponseWriter, r *http.Request) {
	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil || apiKey != cfg.polkaKey {
		respondWithError(w, http.StatusUnauthorized, "Bad api key")
		return
	}

	userID, err := uuid.Parse(polkaEvent.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}
	user, err := cfg.db.GetUserByID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "User not found")
		return
	}

	user, err = cfg.db.UpdateUserSetChirpyRed(
		r.Context(),
		database.UpdateUserSetChirpyRedParams{
			ID:          user.ID,
			IsChirpyRed: true,
		},
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Something went wrong")
		return
	}
	respondWithJSON(w, http.StatusNoContent, nil)
}
