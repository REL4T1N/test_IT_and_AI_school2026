package main

import (
	"encoding/json"
	"net/http"
	"time"
)

// handleOptimizeSync handles HTTP POST requests for the baseline synchronous routing algorithm.
func handleOptimizeSync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req OptimizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	start := time.Now()
	route, totalTime, penalty := OptimizeSync(req)
	execTime := time.Since(start).String()

	resp := OptimizeResponse{
		Route:          route,
		TotalTimeH:     totalTime,
		ExecutionTime:  execTime,
		TrafficPenalty: penalty,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleOptimizeAsync handles HTTP POST requests for the advanced concurrent routing algorithm.
func handleOptimizeAsync(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req OptimizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	start := time.Now()
	route, totalTime, penalty := OptimizeAsync(req)
	execTime := time.Since(start).String()

	resp := OptimizeResponse{
		Route:          route,
		TotalTimeH:     totalTime,
		ExecutionTime:  execTime,
		TrafficPenalty: penalty,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
