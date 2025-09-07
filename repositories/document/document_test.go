package document

import (
	"testing"

	"github.com/StefanTrusnov/document-api/errors"
)

func TestNewDocumentRepository(t *testing.T) {
	repo := NewDocumentRepository()

	if repo == nil {
		t.Fatal("Expected repository to be created, got nil")
	}

	if repo.documents == nil {
		t.Fatal("Expected documents map to be initialized")
	}

	if repo.nextID != 4 {
		t.Errorf("Expected nextID to be 4, got %d", repo.nextID)
	}

	// Check sample data
	if len(repo.documents) != 3 {
		t.Errorf("Expected 3 sample documents, got %d", len(repo.documents))
	}

	// Verify sample documents
	doc1, exists := repo.documents[1]
	if !exists {
		t.Error("Expected document with ID 1 to exist")
	} else {
		if doc1.Name != "Go Programming Tutorial" {
			t.Errorf("Expected first document name to be 'Go Programming Tutorial', got %s", doc1.Name)
		}
	}
}

func TestDocumentRepository_CreateDocument(t *testing.T) {
	repo := NewDocumentRepository()

	req := &Document{
		Name:        "Test Document",
		Description: "Test Description",
	}

	doc, err := repo.CreateDocument(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if doc.ID != 4 {
		t.Errorf("Expected ID to be 4, got %d", doc.ID)
	}

	if doc.Name != "Test Document" {
		t.Errorf("Expected Name to be 'Test Document', got %s", doc.Name)
	}

	if doc.Description != "Test Description" {
		t.Errorf("Expected Description to be 'Test Description', got %s", doc.Description)
	}

	// Verify document was stored
	stored, err := repo.FindDocumentByID(4)
	if err != nil {
		t.Fatalf("Expected document to be stored, got error: %v", err)
	}

	if stored.ID != doc.ID {
		t.Errorf("Expected stored document ID to match created document ID")
	}
}

func TestDocumentRepository_FindDocumentByID(t *testing.T) {
	repo := NewDocumentRepository()

	// Test finding existing document
	doc, err := repo.FindDocumentByID(1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if doc.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", doc.ID)
	}

	if doc.Name != "Go Programming Tutorial" {
		t.Errorf("Expected Name to be 'Go Programming Tutorial', got %s", doc.Name)
	}

	// Test finding non-existent document
	_, err = repo.FindDocumentByID(999)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound, got %v", err)
	}
}

func TestDocumentRepository_DeleteDocument(t *testing.T) {
	repo := NewDocumentRepository()

	// Test deleting existing document
	err := repo.DeleteDocument(1)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify document was deleted
	_, err = repo.FindDocumentByID(1)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound after deletion, got %v", err)
	}

	// Test deleting non-existent document
	err = repo.DeleteDocument(999)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound, got %v", err)
	}
}

func TestDocumentRepository_FindAllDocuments(t *testing.T) {
	repo := NewDocumentRepository()

	docs := repo.FindAllDocuments()
	if len(docs) != 3 {
		t.Errorf("Expected 3 documents, got %d", len(docs))
	}

	// Verify all documents are present (order might vary due to map iteration)
	ids := make(map[int]bool)
	for _, doc := range docs {
		ids[doc.ID] = true
	}

	expectedIDs := []int{1, 2, 3}
	for _, expectedID := range expectedIDs {
		if !ids[expectedID] {
			t.Errorf("Expected document with ID %d to be present", expectedID)
		}
	}
}
