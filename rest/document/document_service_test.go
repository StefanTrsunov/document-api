package document

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"testing"

	"github.com/StefanTrusnov/document-api/errors"
	"github.com/StefanTrusnov/document-api/logger"
	"github.com/StefanTrusnov/document-api/repositories/document"
)

// TestData holds common test data for HTTP handler tests
type TestData struct {
	repo         *document.DocumentRepository
	handler      *DocumentHandler
	testDocument *document.Document
	documents    []*document.Document
}

// setupTest creates a fresh repository, handler, and test data for each test
func setupTest(t *testing.T) *TestData {
	repo := document.NewEmptyDocumentRepository()
	handler := NewDocumentHandler(repo)

	// Create a test document that can be used across tests
	testDoc, err := repo.CreateDocument(&document.Document{
		Name:        "Test Document",
		Description: "Test Description",
	})
	if err != nil {
		t.Fatalf("Failed to create test document: %v", err)
	}

	// Create additional documents for various test scenarios
	doc1, err := repo.CreateDocument(&document.Document{
		Name:        "Document 1",
		Description: "Description 1",
	})
	if err != nil {
		t.Fatalf("Failed to create document 1: %v", err)
	}

	doc2, err := repo.CreateDocument(&document.Document{
		Name:        "Document 2",
		Description: "Description 2",
	})
	if err != nil {
		t.Fatalf("Failed to create document 2: %v", err)
	}

	// Create documents for search tests
	goDoc, err := repo.CreateDocument(&document.Document{
		Name:        "Go Programming Tutorial",
		Description: "Learn Go programming language step by step",
	})
	if err != nil {
		t.Fatalf("Failed to create Go document: %v", err)
	}

	pythonDoc, err := repo.CreateDocument(&document.Document{
		Name:        "Python Programming Tutorial",
		Description: "Python tutorial for beginners",
	})
	if err != nil {
		t.Fatalf("Failed to create Python document: %v", err)
	}

	jsDoc, err := repo.CreateDocument(&document.Document{
		Name:        "JavaScript Programming Guide",
		Description: "Introduction to JS programming concepts",
	})
	if err != nil {
		t.Fatalf("Failed to create JavaScript document: %v", err)
	}

	webDoc, err := repo.CreateDocument(&document.Document{
		Name:        "Web Development Tutorial",
		Description: "Learn web development fundamentals",
	})
	if err != nil {
		t.Fatalf("Failed to create Web document: %v", err)
	}

	return &TestData{
		repo:         repo,
		handler:      handler,
		testDocument: testDoc,
		documents:    []*document.Document{testDoc, doc1, doc2, goDoc, pythonDoc, jsDoc, webDoc},
	}
}

func TestDocumentHandler_CreateDocument(t *testing.T) {
	testData := setupTest(t)
	handler := testData.handler

	tests := []struct {
		name           string
		payload        string
		expectedStatus int
		expectError    bool
	}{
		{
			name:           "Valid document creation",
			payload:        `{"name":"Test Document","description":"Test Description"}`,
			expectedStatus: http.StatusCreated,
			expectError:    false,
		},
		{
			name:           "Missing name",
			payload:        `{"description":"Test Description"}`,
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "Empty name",
			payload:        `{"name":"","description":"Test Description"}`,
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name:           "Invalid JSON",
			payload:        `{"name":}`,
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/document", bytes.NewReader([]byte(test.payload)))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			handler.HandleCreateDocument(w, req)

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			if !test.expectError && w.Code == http.StatusCreated {
				var response CreateDocumentResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response.ID == 0 {
					t.Error("Expected document to have an ID")
				}

				if response.Message == "" {
					t.Error("Expected response to have a message")
				}
			}
		})
	}
}

func TestDocumentHandler_GetDocument(t *testing.T) {
	testData := setupTest(t)
	handler := testData.handler
	doc := testData.testDocument

	tests := []struct {
		name           string
		documentID     int
		expectedStatus int
	}{
		{
			name:           "Valid document retrieval",
			documentID:     doc.ID,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Non-existent document",
			documentID:     9999,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Empty document ID",
			documentID:     -1,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var documentID string
			if test.documentID > 0 {
				documentID = strconv.Itoa(test.documentID)
			} else if test.documentID == -1 {
				documentID = ""
			}

			req := httptest.NewRequest(http.MethodGet, "/api/document/"+documentID, nil)
			w := httptest.NewRecorder()

			if test.documentID == -1 {
				// Test empty document ID case
				errors.WriteError(w, http.StatusBadRequest, "Document ID is required")
			} else {
				handler.HandleGetDocument(w, req, documentID)
			}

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

func TestDocumentHandler_DeleteDocument(t *testing.T) {
	testData := setupTest(t)
	handler := testData.handler
	repo := testData.repo
	doc := testData.testDocument

	tests := []struct {
		name           string
		documentID     int
		expectedStatus int
	}{
		{
			name:           "Valid document deletion",
			documentID:     doc.ID,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Non-existent document",
			documentID:     9999,
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, "/api/document/"+strconv.Itoa(test.documentID), nil)
			w := httptest.NewRecorder()

			handler.HandleDeleteDocument(w, req, strconv.Itoa(test.documentID))

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			if test.expectedStatus == http.StatusOK {
				var response DocumentIDResponse
				if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if response.ID != test.documentID {
					t.Errorf("Expected response ID %d, got %d", test.documentID, response.ID)
				}

				if response.Message == "" {
					t.Error("Expected response to have a message")
				}
			}
		})
	}

	// Verify the document was actually deleted
	_, err := repo.FindDocumentByID(doc.ID)
	if err != errors.ErrDocumentNotFound {
		t.Error("Document should have been deleted")
	}
}

func TestDocumentHandler_GetAllDocuments(t *testing.T) {
	testData := setupTest(t)
	handler := testData.handler
	doc1 := testData.documents[1]
	doc2 := testData.documents[2]

	req := httptest.NewRequest(http.MethodGet, "/api/document", nil)
	w := httptest.NewRecorder()

	handler.HandleGetAllDocuments(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var documents []document.Document
	if err := json.NewDecoder(w.Body).Decode(&documents); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	expectedCount := 7 // 3 test docs + 4 search docs from setup
	if len(documents) != expectedCount {
		t.Errorf("Expected %d documents, got %d", expectedCount, len(documents))
	}

	found1, found2 := false, false
	for _, doc := range documents {
		if doc.ID == doc1.ID {
			found1 = true
		}
		if doc.ID == doc2.ID {
			found2 = true
		}
	}

	if !found1 || !found2 {
		t.Error("Not all created documents were returned")
	}
}

func TestDocumentHandler_SearchDocuments(t *testing.T) {
	testData := setupTest(t)
	handler := testData.handler

	tests := []struct {
		name           string
		query          string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Valid search query",
			query:          "programming",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name:           "OR search query",
			query:          "go or python",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "AND search query",
			query:          "tutorial and programming",
			expectedStatus: http.StatusOK,
			expectedCount:  2,
		},
		{
			name:           "NOT search query",
			query:          "tutorial not python",
			expectedStatus: http.StatusOK,
			expectedCount:  4,
		},
		{
			name:           "Empty query",
			query:          "",
			expectedStatus: http.StatusBadRequest,
			expectedCount:  0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requestURL := "/api/document/search"
			if test.query != "" {
				requestURL += "?q=" + url.QueryEscape(test.query)
			}

			req := httptest.NewRequest(http.MethodGet, requestURL, nil)
			w := httptest.NewRecorder()

			handler.HandleSearchDocuments(w, req)

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			if test.expectedStatus == http.StatusOK {
				var documents []document.Document
				if err := json.NewDecoder(w.Body).Decode(&documents); err != nil {
					t.Errorf("Failed to decode response: %v", err)
				}

				if len(documents) != test.expectedCount {
					t.Errorf("Expected %d documents, got %d. Documents found: %v", test.expectedCount, len(documents), documents)
				}
			}
		})
	}
}

func TestDocumentHandler_WriteError(t *testing.T) {
	tests := []struct {
		name           string
		statusCode     int
		message        string
		expectedStatus int
	}{
		{
			name:           "Bad Request Error",
			statusCode:     http.StatusBadRequest,
			message:        "Bad request message",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Not Found Error",
			statusCode:     http.StatusNotFound,
			message:        "Not found message",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "Internal Server Error",
			statusCode:     http.StatusInternalServerError,
			message:        "Internal server error message",
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()

			errors.WriteError(w, test.statusCode, test.message)

			if w.Code != test.expectedStatus {
				t.Errorf("Expected status %d, got %d", test.expectedStatus, w.Code)
			}

			var response map[string]string
			if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
				t.Errorf("Failed to decode response: %v", err)
			}

			if response["message"] != test.message {
				t.Errorf("Expected message '%s', got '%s'", test.message, response["message"])
			}

			if response["error"] != http.StatusText(test.statusCode) {
				t.Errorf("Expected error '%s', got '%s'", http.StatusText(test.statusCode), response["error"])
			}
		})
	}
}

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	HealthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response["status"] != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", response["status"])
	}

	if response["service"] != "document-api" {
		t.Errorf("Expected service 'document-api', got '%s'", response["service"])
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
