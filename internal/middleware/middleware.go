package middleware

import (
	"log"
	"net/http"
	"time"
)

// Logging Middleware logs the incoming HTTP requests with method, URL, and duration.
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Started %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		duration := time.Since(start)
		log.Printf("Completed %s in %v", r.URL.Path, duration)
	})
}

// CustomResponseMiddleware adds a simple custom header to the response
func CustomResponseMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Lab2-Status", "Completed")
		next.ServeHTTP(w, r)
	})
}
