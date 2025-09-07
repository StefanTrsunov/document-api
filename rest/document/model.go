package document

// CreateDocumentRequest represents the request body for creating a document
type CreateDocumentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CreateDocumentResponse represents the response body for creating a document
type CreateDocumentResponse struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Message     string `json:"message"`
}

// DocumentIDResponse represents a response containing just the document ID
type DocumentIDResponse struct {
	ID      int    `json:"id"`
	Message string `json:"message"`
}
