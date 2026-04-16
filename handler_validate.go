package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func validateChirp(w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(r.Body)
	requestJson := struct {
		Body string `json:"body"`
	}{}

	err := decoder.Decode(&requestJson)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return
	}

	const MAX_CHIRP_SIZE = 140

	if len(requestJson.Body) > MAX_CHIRP_SIZE {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	respondWithJSON(w, 200, struct {
		Valid bool `json:"valid"`
	}{Valid: true})
}
