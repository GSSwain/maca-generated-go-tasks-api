package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	// Initialize the thread-safe in-memory store
	store := NewTaskStore()

	// Initialize the Handler with the store
	handler := NewHandler(store)

	// Initialize the standard library ServeMux
	mux := http.NewServeMux()

	// Register all routes
	handler.RegisterRoutes(mux)

	port := ":8080"
	fmt.Printf("Server starting on port %s...\n", port)

	// Start the HTTP server
	if err := http.ListenAndServe(port, mux); err != nil {
		fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
		os.Exit(1)
	}
}