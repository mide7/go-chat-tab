package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/mide7/chat-tab/internal/api/middlewares"
)

// ParserJSON is a utility function that parses the JSON payload from an HTTP request body
// into a provided target variable.
func ParserJSON(r *http.Request, payload any) error {
	if r.Body == nil {
		return fmt.Errorf("missing request body")
	}
	return json.NewDecoder(r.Body).Decode(payload)
}

// WriteJSON writes the payload as JSON response with the specified status code.
func WriteJSON(w http.ResponseWriter, status int, message string, data any, errors any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	response := middlewares.StandardResponse{
		Status:    status,
		Message:   message,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Data:      data,
		Errors:    errors,
	}

	return json.NewEncoder(w).Encode(response)
}

// WriteError writes an error as JSON response with the specified status code.
func WriteError(w http.ResponseWriter, status int, err error) error {
	return WriteJSON(w, status, err.Error(), nil, err)
}
