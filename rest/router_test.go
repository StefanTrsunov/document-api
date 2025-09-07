package rest

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"

	"github.com/StefanTrusnov/document-api/errors"
	"github.com/StefanTrusnov/document-api/logger"
	"github.com/StefanTrusnov/document-api/repositories/document"
)

func TestDocumentRouter_ServeHTTP(t *testing.T) {
	repo := document.NewDocumentRepository()
	router := NewDocumentRouter(repo)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		expectedStatus int
	}{
		{
			name:           "POST /api/document - Create document",
			method:         http.MethodPost,
			path:           "/api/document",
			body:           `{"name":"Test Document","description":"Test Description"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "GET /api/document - Get all documents",
			method:         http.MethodGet,
			path:           "/api/document",
			body:           "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET /api/document/search?q=test - Search documents",
			method:         http.MethodGet,
			path:           "/api/document/search?q=test",
			body:           "",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "PUT /api/document - Method not allowed",
			method:         http.MethodPut,
			path:           "/api/document",
			body:           "",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "POST /api/document/search - Method not allowed",
			method:         http.MethodPost,
			path:           "/api/document/search",
			body:           "",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "/api/document/ - Empty document ID",
			method:         http.MethodGet,
			path:           "/api/document/",
			body:           "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "/api/unknown - Endpoint not found",
			method:         http.MethodGet,
			path:           "/api/unknown",
			body:           "",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var req *http.Request
			if test.body != "" {
				req = httptest.NewRequest(test.method, test.path, bytes.NewReader([]byte(test.body)))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(test.method, test.path, nil)
			}

			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			// Verify Content-Type header is set
			if contentType := w.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
			}
		})
	}
}

func TestDocumentRouter_GetDocument(t *testing.T) {
	repo := document.NewDocumentRepository()
	router := NewDocumentRouter(repo)

	// Create a test document
	doc, err := repo.CreateDocument(&document.Document{
		Name:        "Test Document",
		Description: "Test Description",
	})
	if err != nil {
		t.Fatalf("Failed to create test document: %v", err)
	}

	tests := []struct {
		name           string
		documentID     string
		expectedStatus int
	}{
		{
			name:           "Valid document retrieval",
			documentID:     strconv.Itoa(doc.ID),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Non-existent document",
			documentID:     "9999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Invalid document ID",
			documentID:     "invalid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/document/"+test.documentID, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			if test.expectedStatus == http.StatusOK {
				var retrievedDoc document.Document
				if err := json.NewDecoder(w.Body).Decode(&retrievedDoc); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if retrievedDoc.ID != doc.ID {
					t.Errorf("Expected document ID %d, got %d", doc.ID, retrievedDoc.ID)
				}
			}
		})
	}
}

func TestDocumentRouter_DeleteDocument(t *testing.T) {
	repo := document.NewDocumentRepository()
	router := NewDocumentRouter(repo)

	// Create a test document
	doc, err := repo.CreateDocument(&document.Document{
		Name:        "Test Document",
		Description: "Test Description",
	})
	if err != nil {
		t.Fatalf("Failed to create test document: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/document/"+strconv.Itoa(doc.ID), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	// Verify the document was actually deleted
	_, err = repo.FindDocumentByID(doc.ID)
	if err != errors.ErrDocumentNotFound {
		t.Error("Document should have been deleted")
	}
}

// TestMain sets up the test environment
func TestMain(m *testing.M) {
	// Initialize logger for all tests
	logger.Init(logger.Config{
		Level:  logger.LevelInfo,
		Format: "text",
	})

	// Run tests and exit with the result
	os.Exit(m.Run())
}
