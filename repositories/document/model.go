package document

// Document represents a document with ID, name, and description
type Document struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// SearchQuery represents a search query with AND, OR, NOT operations
type SearchQuery struct {
	Query string `json:"query"`
}

// CreateDocumentRequest represents the request body for creating a document
type CreateDocumentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
