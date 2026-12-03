package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

func sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	// sets the response content type to json
	w.Header().Set("Content-Type", "application/json")

	// sets the http status code
	w.WriteHeader(statusCode)

	// sends the error message as JSON
	json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func handleJSONError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError

	if errors.As(err, &maxBytesError) {
		sendErrorResponse(w, "Request body too large", http.StatusRequestEntityTooLarge)
		return
	}

	sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest)
}
