package document

// DocumentRepositoryInterface defines all document-related repository operations
type DocumentRepositoryInterface interface {
	// CreateDocument creates a new document with the provided request data
	// Returns the created document with assigned ID or an error if creation fails
	CreateDocument(req *Document) (*Document, error)

	// FindDocumentByID retrieves a document by its unique identifier
	// Returns the document if found, or ErrDocumentNotFound if not exists
	FindDocumentByID(docID int) (*Document, error)

	// FindAllDocuments returns all documents stored in the repository
	// Returns a slice of all documents, empty slice if no documents exist
	FindAllDocuments() []*Document

	// DeleteDocument removes a document by its unique identifier
	// Returns ErrDocumentNotFound if the document doesn't exist
	DeleteDocument(docID int) error

	// SearchDocuments performs a text search across document names and descriptions
	// Supports boolean operations: AND, OR, NOT with parentheses for grouping
	// Examples:
	//   - "go" - finds documents containing "go"
	//   - "go AND tutorial" - finds documents containing both "go" and "tutorial"
	//   - "python OR java" - finds documents containing either "python" or "java"
	//   - "programming NOT beginner" - finds documents not containing "beginner" and containing "programming"
	//   - "go OR python AND tutorial" - complex queries with grouping
	SearchDocuments(query *SearchQuery) ([]*Document, error)
}
