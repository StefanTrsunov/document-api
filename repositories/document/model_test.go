package document

import (
	"testing"
)

func TestDocument_Struct(t *testing.T) {
	doc := Document{
		ID:          1,
		Name:        "Test Document",
		Description: "This is a test document",
	}

	if doc.ID != 1 {
		t.Errorf("Expected ID to be 1, got %d", doc.ID)
	}

	if doc.Name != "Test Document" {
		t.Errorf("Expected Name to be 'Test Document', got %s", doc.Name)
	}

	if doc.Description != "This is a test document" {
		t.Errorf("Expected Description to be 'This is a test document', got %s", doc.Description)
	}
}

func TestSearchQuery_Struct(t *testing.T) {
	query := SearchQuery{
		Query: "test query",
	}

	if query.Query != "test query" {
		t.Errorf("Expected Query to be 'test query', got %s", query.Query)
	}
}

func TestCreateDocumentRequest_Struct(t *testing.T) {
	req := CreateDocumentRequest{
		Name:        "New Document",
		Description: "A new document description",
	}

	if req.Name != "New Document" {
		t.Errorf("Expected Name to be 'New Document', got %s", req.Name)
	}

	if req.Description != "A new document description" {
		t.Errorf("Expected Description to be 'A new document description', got %s", req.Description)
	}
}
