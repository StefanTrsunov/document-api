package document

import "net/http"

// SetupDocumentRouting sets up the routing for Document API with http.ServeMux
func SetupDocumentRouting(mux *http.ServeMux, documentHandler *DocumentHandler) {
	// POST /api/document - Create document
	// GET /api/document - Get all documents
	mux.HandleFunc("/api/document", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			documentHandler.HandleCreateDocument(w, r)
		case http.MethodGet:
			documentHandler.HandleGetAllDocuments(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// GET /api/document/:id - Get document by ID
	// DELETE /api/document/:id - Delete document by ID
	mux.HandleFunc("/api/document/", func(w http.ResponseWriter, r *http.Request) {
		// Extract document ID from path
		path := r.URL.Path
		if path == "/api/document/" {
			http.Error(w, "Document ID is required", http.StatusBadRequest)
			return
		}

		// Extract document ID by removing the "/api/document/" prefix
		documentID := path[len("/api/document/"):]
		if documentID == "" {
			http.Error(w, "Document ID is required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			documentHandler.HandleGetDocument(w, r, documentID)
		case http.MethodDelete:
			documentHandler.HandleDeleteDocument(w, r, documentID)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// GET /api/document/search - Search documents
	mux.HandleFunc("/api/document/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			documentHandler.HandleSearchDocuments(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
