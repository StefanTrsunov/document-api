package document

import (
	"strings"

	"github.com/StefanTrusnov/document-api/errors"
)

// CreateDocument creates a new document with the provided request data
func (r *DocumentRepository) CreateDocument(req *Document) (*Document, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	document := &Document{
		ID:          r.nextID,
		Name:        req.Name,
		Description: req.Description,
	}

	r.documents[r.nextID] = document
	r.nextID++

	return document, nil
}

// FindDocumentByID retrieves a document by its unique identifier
func (r *DocumentRepository) FindDocumentByID(id int) (*Document, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	doc, exists := r.documents[id]
	if !exists {
		return nil, errors.ErrDocumentNotFound
	}

	return doc, nil
}

// DeleteDocument removes a document by ID
func (r *DocumentRepository) DeleteDocument(id int) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	if _, exists := r.documents[id]; !exists {
		return errors.ErrDocumentNotFound
	}

	delete(r.documents, id)
	return nil
}

// FindAllDocuments returns all documents
func (r *DocumentRepository) FindAllDocuments() []*Document {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	documents := make([]*Document, 0, len(r.documents))
	for _, doc := range r.documents {
		documents = append(documents, doc)
	}

	return documents
}

// SearchDocuments searches documents by name and description with AND, OR, NOT operations
func (r *DocumentRepository) SearchDocuments(query *SearchQuery) ([]*Document, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	if query.Query == "" {
		return r.FindAllDocuments(), nil
	}

	var results []*Document
	for _, doc := range r.documents {
		if r.matchesQuery(doc, query.Query) {
			results = append(results, doc)
		}
	}

	return results, nil
}

// matchesQuery evaluates if a document matches the search query
// Supports AND, OR, NOT operations with proper precedence (AND before OR)
func (r *DocumentRepository) matchesQuery(doc *Document, query string) bool {
	docText := strings.ToLower(doc.Name + " " + doc.Description)
	query = strings.ToLower(strings.TrimSpace(query))

	// Handle OR operations (lowest precedence - evaluate last)
	// Split on OR and evaluate each part independently
	if strings.Contains(query, " or ") {
		orParts := strings.Split(query, " or ")
		for _, part := range orParts {
			if r.matchesQuery(doc, strings.TrimSpace(part)) {
				return true
			}
		}
		return false
	}

	// Handle AND operations (higher precedence than OR)
	if strings.Contains(query, " and ") {
		andParts := strings.Split(query, " and ")
		for _, part := range andParts {
			if !r.matchesQuery(doc, strings.TrimSpace(part)) {
				return false
			}
		}
		return true
	}

	// Handle NOT operation (highest precedence)
	if strings.Contains(query, " not ") {
		notParts := strings.Split(query, " not ")
		// All parts should NOT be present in the text
		for _, part := range notParts {
			term := strings.TrimSpace(part)
			if term != "" && strings.Contains(docText, term) {
				return false
			}
		}
		return true
	}

	// Simple term matching
	return strings.Contains(docText, query)
}
