package main

import (
	"log"
	"net/http"
)

// main initializes the HTTP server and registers API endpoints.
func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/v1/optimize/sync", handleOptimizeSync)
	mux.HandleFunc("/api/v1/optimize/async", handleOptimizeAsync)

	log.Println("Go Optimizer Service running on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
