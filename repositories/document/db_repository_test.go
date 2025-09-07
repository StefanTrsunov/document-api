package document

import (
	"testing"

	"github.com/StefanTrusnov/document-api/errors"
)

// TestData holds common test data and repository instance
type TestData struct {
	repo          *DocumentRepository
	testDocument  *Document
	documents     []*Document
	searchQueries []SearchQuery
}

// setupTest creates a fresh repository and test data for each test
func setupTest(t *testing.T) *TestData {
	repo := &DocumentRepository{
		documents: make(map[int]*Document),
		nextID:    1,
	}

	// Add the hardcoded documents manually to match expectations
	repo.documents[1] = &Document{
		ID:          1,
		Name:        "Go Programming Tutorial",
		Description: "A comprehensive tutorial to Go programming language",
	}
	repo.documents[2] = &Document{
		ID:          2,
		Name:        "Python Tutorial",
		Description: "Learn Python programming tutorial for beginners",
	}
	repo.documents[3] = &Document{
		ID:          3,
		Name:        "API Guide",
		Description: "Best practices guide for RESTful API design",
	}
	repo.nextID = 4

	testDoc, err := repo.CreateDocument(&Document{
		Name:        "Test Document",
		Description: "Test Description",
	})
	if err != nil {
		t.Fatalf("Failed to create test document: %v", err)
	}

	// Create additional documents for search tests
	pythonDoc, err := repo.CreateDocument(&Document{
		Name:        "Python Programming Guide",
		Description: "Python programming tutorial for beginners",
	})
	if err != nil {
		t.Fatalf("Failed to create Python document: %v", err)
	}

	rustDoc, err := repo.CreateDocument(&Document{
		Name:        "Rust Programming",
		Description: "Learn Rust language",
	})
	if err != nil {
		t.Fatalf("Failed to create Rust document: %v", err)
	}

	cppDoc, err := repo.CreateDocument(&Document{
		Name:        "C++ Guide",
		Description: "C++ programming tutorial",
	})
	if err != nil {
		t.Fatalf("Failed to create C++ document: %v", err)
	}

	return &TestData{
		repo:         repo,
		testDocument: testDoc,
		documents:    []*Document{testDoc, pythonDoc, rustDoc, cppDoc},
		searchQueries: []SearchQuery{
			{Query: ""},
			{Query: "go"},
			{Query: "python"},
			{Query: "tutorial"},
			{Query: "nonexistent"},
		},
	}
}

func TestDocumentRepository_GetByID(t *testing.T) {
	testData := setupTest(t)
	repo := testData.repo
	doc := testData.testDocument

	// Test getting non-existent document
	_, err := repo.FindDocumentByID(9999)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound, got %v", err)
	}

	// Test getting existing document (using pre-created document)
	retrieved, err := repo.FindDocumentByID(doc.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrieved.ID != doc.ID {
		t.Errorf("Expected ID %d, got %d", doc.ID, retrieved.ID)
	}

	if retrieved.Name != doc.Name {
		t.Errorf("Expected name '%s', got '%s'", doc.Name, retrieved.Name)
	}

	if retrieved.Description != doc.Description {
		t.Errorf("Expected description '%s', got '%s'", doc.Description, retrieved.Description)
	}
}

func TestDocumentRepository_Delete(t *testing.T) {
	testData := setupTest(t)
	repo := testData.repo
	doc := testData.testDocument

	// Test deleting non-existent document
	err := repo.DeleteDocument(9999)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound, got %v", err)
	}

	// Delete the pre-created document
	err = repo.DeleteDocument(doc.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Verify the document is deleted
	_, err = repo.FindDocumentByID(doc.ID)
	if err != errors.ErrDocumentNotFound {
		t.Errorf("Expected ErrDocumentNotFound after deletion, got %v", err)
	}
}

func TestDocumentRepository_GetAll(t *testing.T) {
	testData := setupTest(t)
	repo := testData.repo

	// Check all documents (includes initial hardcoded + setup documents)
	documents := repo.FindAllDocuments()
	expectedCount := 7 // 3 hardcoded + 4 from setup
	if len(documents) != expectedCount {
		t.Errorf("Expected %d documents, got %d", expectedCount, len(documents))
	}

	// Create an additional document
	newDoc, err := repo.CreateDocument(&Document{
		Name:        "Additional Test Document",
		Description: "Additional Test Description",
	})
	if err != nil {
		t.Fatalf("Failed to create document: %v", err)
	}

	// Check all documents again
	documents = repo.FindAllDocuments()
	expectedCount = 8
	if len(documents) != expectedCount {
		t.Errorf("Expected %d documents, got %d", expectedCount, len(documents))
	}

	found := false
	for _, doc := range documents {
		if doc.ID == newDoc.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("New document not found in GetAll results")
	}
}

func TestDocumentRepository_Search_Basic(t *testing.T) {
	testData := setupTest(t)
	repo := testData.repo

	tests := []struct {
		name        string
		query       string
		expectCount int
	}{
		{"Empty query", "", 7},
		{"Search for 'go'", "go", 1},
		{"Search for 'python'", "python", 2},
		{"Search for 'tutorial'", "tutorial", 4},
		{"Non-existent term", "nonexistent", 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results, err := repo.SearchDocuments(&SearchQuery{Query: test.query})
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			if len(results) != test.expectCount {
				t.Errorf("Expected %d results for query '%s', got %d", test.expectCount, test.query, len(results))
			}
		})
	}
}

func TestDocumentRepository_Search_ANDOperations(t *testing.T) {
	repo := &DocumentRepository{
		documents: make(map[int]*Document),
		nextID:    1,
	}

	repo.CreateDocument(&Document{
		Name:        "Go Programming Tutorial",
		Description: "Learn Go programming language basics",
	})
	repo.CreateDocument(&Document{
		Name:        "Python Programming Guide",
		Description: "Python programming tutorial for beginners",
	})

	tests := []struct {
		name        string
		query       string
		expectCount int
	}{
		{"AND operation: go AND programming", "go AND programming", 1},
		{"AND operation: python AND tutorial", "python AND tutorial", 1},
		{"AND operation: tutorial AND programming", "tutorial AND programming", 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results, err := repo.SearchDocuments(&SearchQuery{Query: test.query})
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			if len(results) != test.expectCount {
				t.Errorf("Expected %d results for query '%s', got %d", test.expectCount, test.query, len(results))
			}
		})
	}
}

func TestDocumentRepository_Search_OROperations(t *testing.T) {
	testData := setupTest(t)
	repo := testData.repo

	tests := []struct {
		name        string
		query       string
		expectCount int
	}{
		{"OR operation: rust OR c++", "rust OR c++", 2},
		{"OR operation: guide OR tutorial", "guide OR tutorial", 5},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			results, err := repo.SearchDocuments(&SearchQuery{Query: test.query})
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			if len(results) != test.expectCount {
				t.Errorf("Expected %d results for query '%s', got %d", test.expectCount, test.query, len(results))
			}
		})
	}
}

func TestDocumentRepository_Search_NOTOperations_Debug(t *testing.T) {
	repo := &DocumentRepository{
		documents: make(map[int]*Document),
		nextID:    1,
	}

	// Add specific documents for NOT testing
	doc1, _ := repo.CreateDocument(&Document{
		Name:        "Go Programming Tutorial",
		Description: "Learn Go programming language basics",
	})
	doc2, _ := repo.CreateDocument(&Document{
		Name:        "Python Programming Guide",
		Description: "Python programming tutorial for beginners",
	})
	doc3, _ := repo.CreateDocument(&Document{
		Name:        "API Design Guide",
		Description: "Best practices for API development",
	})

	t.Logf("Test documents:")
	t.Logf("  Doc1: %s - %s", doc1.Name, doc1.Description)
	t.Logf("  Doc2: %s - %s", doc2.Name, doc2.Description)
	t.Logf("  Doc3: %s - %s", doc3.Name, doc3.Description)

	// Test a simple NOT operation
	query := "not go"
	results, err := repo.SearchDocuments(&SearchQuery{Query: query})
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	t.Logf("Query: '%s'", query)
	t.Logf("Results count: %d", len(results))
	for _, doc := range results {
		t.Logf("  - ID: %d, Name: %s, Description: %s", doc.ID, doc.Name, doc.Description)
	}

	// Test another NOT operation
	query2 := "not API"
	results2, err2 := repo.SearchDocuments(&SearchQuery{Query: query2})
	if err2 != nil {
		t.Errorf("Expected no error, got %v", err2)
	}

	t.Logf("Query: '%s'", query2)
	t.Logf("Results count: %d", len(results2))
	for _, doc := range results2 {
		t.Logf("  - ID: %d, Name: %s, Description: %s", doc.ID, doc.Name, doc.Description)
	}

	// Test combination: programming and not go
	query3 := "programming and not go"
	results3, err3 := repo.SearchDocuments(&SearchQuery{Query: query3})
	if err3 != nil {
		t.Errorf("Expected no error, got %v", err3)
	}

	t.Logf("Query: '%s'", query3)
	t.Logf("Results count: %d", len(results3))
	for _, doc := range results3 {
		t.Logf("  - ID: %d, Name: %s, Description: %s", doc.ID, doc.Name, doc.Description)
	}

	// Test the user's specific case: "go not programming" (should not have go AND NOT programming)
	query4 := "go not programming"
	results4, err4 := repo.SearchDocuments(&SearchQuery{Query: query4})
	if err4 != nil {
		t.Errorf("Expected no error, got %v", err4)
	}

	t.Logf("Query: '%s' (interpreted as: go AND NOT programming)", query4)
	t.Logf("Results count: %d", len(results4))
	for _, doc := range results4 {
		t.Logf("  - ID: %d, Name: %s, Description: %s", doc.ID, doc.Name, doc.Description)
	}

	// Test the alternative pattern: "not go programming" (should be NOT go AND NOT programming)
	query5 := "not go programming"
	results5, err5 := repo.SearchDocuments(&SearchQuery{Query: query5})
	if err5 != nil {
		t.Errorf("Expected no error, got %v", err5)
	}

	t.Logf("Query: '%s' (interpreted as: NOT go AND NOT programming)", query5)
	t.Logf("Results count: %d", len(results5))
	for _, doc := range results5 {
		t.Logf("  - ID: %d, Name: %s, Description: %s", doc.ID, doc.Name, doc.Description)
	}

}
