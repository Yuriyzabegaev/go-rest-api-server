package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	if code > 499 {
		log.Printf("Responding with status code: %d, error: %v", code, msg)
	}
	respondWithJSON(w, code, struct {
		Error string `json:"error"`
	}{Error: msg})
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	w.WriteHeader(code)

	if payload == nil || payload == struct{}{} {
		return
	}

	payloadData, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal json from %v. Error: %v", payload, err)
	}

	if _, err := w.Write(payloadData); err != nil {
		log.Printf("Failed to send response to %v. Error: %v", payload, err)
	}
}

func decodeJsonRequest(w http.ResponseWriter, r *http.Request, requestJson any) error {
	decoder := json.NewDecoder(r.Body)

	err := decoder.Decode(&requestJson)
	if err != nil {
		log.Printf("Error decoding parameters: %s", err)
		respondWithError(w, 400, "Something went wrong")
		return err
	}
	return nil
}
