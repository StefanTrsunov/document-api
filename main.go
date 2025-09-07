package main

import (
	"net/http"

	"github.com/StefanTrusnov/document-api/config"
	"github.com/StefanTrusnov/document-api/logger"
	documentRepo "github.com/StefanTrusnov/document-api/repositories/document"
	documentHandler "github.com/StefanTrusnov/document-api/rest/document"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger.Init(logger.Config{
		Level:  logger.LogLevel(cfg.LogLevel),
		Format: cfg.LogFormat,
	})

	logger.Info("Starting document API server")

	// Initialize repository
	repo := documentRepo.NewDocumentRepository()
	logger.Debug("Document repository initialized")

	// Initialize handlers
	docHandler := documentHandler.NewDocumentHandler(repo)
	logger.Debug("Document handlers initialized")

	// Create router
	mux := http.NewServeMux()

	// Option 1: Use the new centralized DocumentRouter (cleaner approach)
	// Comment out the current approach below and uncomment these lines to use the new router:
	// docRouter := rest.NewDocumentRouter(repo)
	// mux.Handle("/api/document", docRouter)
	// mux.Handle("/api/document/", docRouter)

	// Option 2: Use the existing approach (current implementation)
	// Register routes
	documentHandler.SetupDocumentRouting(mux, docHandler)
	mux.HandleFunc("/health", documentHandler.HealthHandler)
	logger.Debug("Routes registered")

	// Add CORS middleware
	handler := logger.EnableCORS(mux)

	// Add logging middleware
	handler = logger.HTTPMiddleware(handler)

	// Start server
	addr := cfg.GetAddr()
	displayAddr := addr
	if cfg.Host == "" {
		displayAddr = "localhost:" + cfg.Port
	}

	logger.WithField("address", addr).Info("Server starting")
	logger.WithField("health_check", "http://"+displayAddr+"/health").Info("Health check endpoint available")

	logger.Info("Available API endpoints:")
	logger.Info("  POST   /api/document          - Create document")
	logger.Info("  GET    /api/document          - Get all documents")
	logger.Info("  GET    /api/document/:id      - Get document by ID")
	logger.Info("  DELETE /api/document/:id      - Delete document by ID")
	logger.Info("  GET    /api/document/search?q=query - Search documents")

	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.WithError(err).Fatal("Server failed to start")
	}
}
