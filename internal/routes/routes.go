package routes

import (
	"net/http"

	"github.com/AlexG-SYS/lab2_alex_guerra/internal/handlers"
	"github.com/AlexG-SYS/lab2_alex_guerra/internal/middleware"
)

// SetupRoutes configures the HTTP routes and applies middleware
func SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Define your routes and handlers here
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/home", handlers.HomeHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)

	// Apply middleware
	loggedMux := middleware.LoggingMiddleware(mux)
	finalHandler := middleware.CustomResponseMiddleware(loggedMux)

	return finalHandler
}
