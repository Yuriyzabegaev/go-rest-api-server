package main

import (
	"errors"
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

func validateChirp(chirp string) (string, error) {
	if len(chirp) > MAX_CHIRP_SIZE {
		return "", errors.New("Chirp is too long.")
	}

	chirpWords := strings.Split(chirp, " ")
	for _, censored := range CENSORED_WORDS {
		replaceWord(chirpWords, censored, "****")
	}

	return strings.Join(chirpWords, " "), nil
}
