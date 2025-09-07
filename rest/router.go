package rest

import (
	"net/http"
	"strings"

	"github.com/StefanTrusnov/document-api/errors"
	"github.com/StefanTrusnov/document-api/logger"
	"github.com/StefanTrusnov/document-api/repositories/document"
	documentHandler "github.com/StefanTrusnov/document-api/rest/document"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// DocumentRouter handles HTTP routing for document endpoints
type DocumentRouter struct {
	handler *documentHandler.DocumentHandler
}

// NewDocumentRouter creates a new document router with repository dependency
func NewDocumentRouter(repo document.DocumentRepositoryInterface) *DocumentRouter {
	return &DocumentRouter{
		handler: documentHandler.NewDocumentHandler(repo),
	}
}

// ServeHTTP implements the http.Handler interface for document routes
func (dr *DocumentRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Log incoming request
	logger.WithFields(map[string]interface{}{
		"method": r.Method,
		"path":   r.URL.Path,
		"query":  r.URL.RawQuery,
	}).Info("Incoming request")

	// Create a response writer that captures status code
	wrappedWriter := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

	// Set common headers
	wrappedWriter.Header().Set("Content-Type", "application/json")

	// Extract the path
	path := strings.TrimPrefix(r.URL.Path, "/api/document")

	switch {
	case path == "":
		switch r.Method {
		case http.MethodPost:
			dr.handler.HandleCreateDocument(wrappedWriter, r)
		case http.MethodGet:
			dr.handler.HandleGetAllDocuments(wrappedWriter, r)
		default:
			errors.WriteError(wrappedWriter, http.StatusMethodNotAllowed, "Method not allowed")
		}
	case path == "/search":
		if r.Method == http.MethodGet {
			dr.handler.HandleSearchDocuments(wrappedWriter, r)
		} else {
			errors.WriteError(wrappedWriter, http.StatusMethodNotAllowed, "Method not allowed")
		}
	case strings.HasPrefix(path, "/"):
		// Extract document ID from path
		documentID := strings.TrimPrefix(path, "/")
		if documentID == "" {
			errors.WriteError(wrappedWriter, http.StatusBadRequest, "Document ID is required")
			return
		}

		switch r.Method {
		case http.MethodGet:
			dr.handler.HandleGetDocument(wrappedWriter, r, documentID)
		case http.MethodDelete:
			dr.handler.HandleDeleteDocument(wrappedWriter, r, documentID)
		default:
			errors.WriteError(wrappedWriter, http.StatusMethodNotAllowed, "Method not allowed")
		}
	default:
		errors.WriteError(wrappedWriter, http.StatusNotFound, "Endpoint not found")
	}

	// Log request completion
	logger.WithFields(map[string]interface{}{
		"method": r.Method,
		"path":   r.URL.Path,
		"status": wrappedWriter.statusCode,
	}).Info("Request completed")
}

// NewDocumentHandler creates a new document handler (deprecated, use NewDocumentRouter)
func NewDocumentHandler(repo document.DocumentRepositoryInterface) *documentHandler.DocumentHandler {
	return documentHandler.NewDocumentHandler(repo)
}

// HealthHandler handles health check requests
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	documentHandler.HealthHandler(w, r)
}
