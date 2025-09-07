package logger

import (
	"net/http"
)

// responseWriter wraps http.ResponseWriter to capture status code
type ResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *ResponseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// HTTPMiddleware returns a middleware that logs HTTP requests
func HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Create a response writer that captures status code
		wrappedWriter := &ResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		// Log incoming request
		WithFields(map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
			"query":  r.URL.RawQuery,
		}).Info("Incoming request")

		// Call the next handler
		next.ServeHTTP(wrappedWriter, r)

		// Log request completion
		WithFields(map[string]interface{}{
			"method": r.Method,
			"path":   r.URL.Path,
			"status": wrappedWriter.statusCode,
		}).Info("Request completed")
	})
}

// enableCORS adds CORS headers to all responses
func EnableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
