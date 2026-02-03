package handlers

import (
	"fmt"
	"net/http"
)

// HomeHandler handles requests to the /home route
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the Home Page!")
}

// LoginHandler handles requests to the /login route
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to the Login Page!")
}
