package document

import "sync"

// DocumentRepository is an in-memory implementation of DocumentRepositoryInterface
type DocumentRepository struct {
	documents map[int]*Document
	mutex     sync.RWMutex
	nextID    int
}

// NewDocumentRepository creates a new in-memory document repository with sample data
func NewDocumentRepository() *DocumentRepository {
	repo := &DocumentRepository{
		documents: make(map[int]*Document),
		nextID:    1,
	}

	// Add some sample documents that match the test expectations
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

	return repo
}

// NewEmptyDocumentRepository creates a new in-memory document repository without sample data for testing
func NewEmptyDocumentRepository() *DocumentRepository {
	return &DocumentRepository{
		documents: make(map[int]*Document),
		nextID:    1,
	}
}
