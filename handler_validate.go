package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const MAX_CHIRP_SIZE = 140

var CENSORED_WORDS = []string{"kerfuffle", "sharbert", "fornax"}

func replaceWord(input []string, wordToReplace, replaceWith string) {
	wordToReplace = strings.ToLower(wordToReplace)
	for idx, word := range input {
		if strings.ToLower(word) == wordToReplace {
			input[idx] = replaceWith
		}
	}
}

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

	if len(requestJson.Body) > MAX_CHIRP_SIZE {
		respondWithError(w, 400, "Chirp is too long")
		return
	}

	chirpWords := strings.Split(requestJson.Body, " ")
	for _, censored := range CENSORED_WORDS {
		replaceWord(chirpWords, censored, "****")
	}
	censoredChip := strings.Join(chirpWords, " ")

	respondWithJSON(w, 200, struct {
		CleanedBody string `json:"cleaned_body"`
	}{CleanedBody: censoredChip})
}
