package document

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/StefanTrusnov/document-api/errors"
	"github.com/StefanTrusnov/document-api/logger"
	repo "github.com/StefanTrusnov/document-api/repositories/document"
)

// DocumentHandler handles HTTP requests for documents using the repository layer
type DocumentHandler struct {
	repo repo.DocumentRepositoryInterface
}

// NewDocumentHandler creates a new document handler with repository dependency
func NewDocumentHandler(repo repo.DocumentRepositoryInterface) *DocumentHandler {
	return &DocumentHandler{
		repo: repo,
	}
}

// HandleCreateDocument handles POST /api/document
func (h *DocumentHandler) HandleCreateDocument(w http.ResponseWriter, r *http.Request) {
	logger.Debug("Creating new document")

	var req CreateDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logger.WithError(err).Warn("Failed to decode JSON payload")
		errors.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	if req.Name == "" {
		logger.Warn("Document creation failed: name is required")
		errors.WriteError(w, http.StatusBadRequest, "Invalid input: name is required and must not exceed limits")
		return
	}

	document, err := h.repo.CreateDocument(&repo.Document{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		logger.WithError(err).Error("Failed to create document")
		errors.WriteError(w, http.StatusInternalServerError, "Failed to create document")
		return
	}

	logger.WithField("document_id", document.ID).Info("Document created successfully")

	response := CreateDocumentResponse{
		ID:          document.ID,
		Name:        document.Name,
		Description: document.Description,
		Message:     "Document created successfully",
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// HandleGetDocument handles GET /api/document/:id
func (h *DocumentHandler) HandleGetDocument(w http.ResponseWriter, r *http.Request, documentID string) {
	id, err := strconv.Atoi(documentID)
	if err != nil {
		errors.WriteError(w, http.StatusBadRequest, "Invalid document ID")
		return
	}

	doc, err := h.repo.FindDocumentByID(id)
	if err != nil {
		if err == errors.ErrDocumentNotFound {
			errors.WriteError(w, http.StatusNotFound, "Document not found")
		} else {
			errors.WriteError(w, http.StatusInternalServerError, "Failed to retrieve document")
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}

// HandleDeleteDocument handles DELETE /api/document/:id
func (h *DocumentHandler) HandleDeleteDocument(w http.ResponseWriter, r *http.Request, documentID string) {
	id, err := strconv.Atoi(documentID)
	if err != nil {
		errors.WriteError(w, http.StatusBadRequest, "Invalid document ID")
		return
	}

	err = h.repo.DeleteDocument(id)
	if err != nil {
		if err == errors.ErrDocumentNotFound {
			errors.WriteError(w, http.StatusNotFound, "Document not found")
		} else {
			errors.WriteError(w, http.StatusInternalServerError, "Failed to delete document")
		}
		return
	}

	response := DocumentIDResponse{
		ID:      id,
		Message: "Document deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HandleGetAllDocuments handles GET /api/document
func (h *DocumentHandler) HandleGetAllDocuments(w http.ResponseWriter, r *http.Request) {
	documents := h.repo.FindAllDocuments()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(documents)
}

// HandleSearchDocuments handles GET /api/document/search?q=query
func (h *DocumentHandler) HandleSearchDocuments(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	if query == "" {
		errors.WriteError(w, http.StatusBadRequest, "Query parameter 'q' is required")
		return
	}

	logger.WithField("search_query", query).Debug("Processing search query")

	documents, err := h.repo.SearchDocuments(&repo.SearchQuery{
		Query: query,
	})
	if err != nil {
		errors.WriteError(w, http.StatusInternalServerError, "Search failed")
		return
	}

	logger.WithField("result_count", len(documents)).Debug("Search completed")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(documents)
}

// HealthHandler handles health check requests
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	logger.Debug("Health check requested")

	w.Header().Set("Content-Type", "application/json")
	response := map[string]string{
		"status":  "healthy",
		"service": "document-api",
	}
	json.NewEncoder(w).Encode(response)
}
