package errors

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	// ErrDocumentNotFound is returned when a document is not found
	ErrDocumentNotFound = errors.New("document not found")
)

// WriteError writes an error response
func WriteError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	errorResponse := map[string]string{
		"error":   http.StatusText(statusCode),
		"message": message,
	}
	json.NewEncoder(w).Encode(errorResponse)
}
