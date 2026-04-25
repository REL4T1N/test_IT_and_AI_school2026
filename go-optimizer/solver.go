package main

import (
	"math"
	"runtime"
	"sync"
)

// NearestNeighbor provides a fast heuristic solution (O(n^2)) for the Traveling Salesperson Problem.
func NearestNeighbor(locations []Location, penalty float64) ([]Location, float64) {
	if len(locations) == 0 {
		return nil, 0
	}
	visited := make(map[string]bool)
	route := []Location{locations[0]}
	visited[locations[0].ID] = true
	totalTime := 0.0

	for len(route) < len(locations) {
		last := route[len(route)-1]
		nextIdx := -1
		minDist := math.MaxFloat64

		for i, loc := range locations {
			if !visited[loc.ID] {
				d := Distance(last, loc) * penalty
				if d < minDist {
					minDist = d
					nextIdx = i
				}
			}
		}
		if nextIdx != -1 {
			visited[locations[nextIdx].ID] = true
			route = append(route, locations[nextIdx])
			totalTime += minDist
		}
	}
	return route, totalTime
}

// OptimizeSync calculates the route synchronously using the Nearest Neighbor heuristic as a baseline.
func OptimizeSync(req OptimizeRequest) ([]string, float64, float64) {
	penalty := CalculatePenalty(req.Weather, req.Hour, req.DayOfWeek)
	bestRoute, bestTime := NearestNeighbor(req.Locations, penalty)

	var routeNames []string
	for _, loc := range bestRoute {
		routeNames = append(routeNames, loc.Name)
	}
	return routeNames, bestTime, penalty
}

// OptimizeAsync selects the optimal routing algorithm based on the dataset size.
// It uses a concurrent brute-force approach for small datasets and falls back to a heuristic for larger ones.
func OptimizeAsync(req OptimizeRequest) ([]string, float64, float64) {
	penalty := CalculatePenalty(req.Weather, req.Hour, req.DayOfWeek)
	var bestRoute []Location
	var bestTime float64

	if len(req.Locations) > 10 {
		bestRoute, bestTime = NearestNeighbor(req.Locations, penalty)
	} else {
		permutations := Permute(req.Locations)
		numWorkers := runtime.NumCPU()

		if numWorkers > len(permutations) {
			numWorkers = len(permutations)
		}

		results := make(chan RouteResult, numWorkers)
		var wg sync.WaitGroup
		chunkSize := (len(permutations) + numWorkers - 1) / numWorkers

		for i := 0; i < numWorkers; i++ {
			start := i * chunkSize
			end := start + chunkSize
			if end > len(permutations) {
				end = len(permutations)
			}
			if start >= len(permutations) {
				break
			}

			wg.Add(1)
			go func(perms [][]Location) {
				defer wg.Done()
				localBestTime := math.MaxFloat64
				var localBestRoute []Location

				for _, p := range perms {
					time := EvaluateRoute(p, penalty)
					if time < localBestTime {
						localBestTime = time
						localBestRoute = p
					}
				}
				results <- RouteResult{Time: localBestTime, Route: localBestRoute}
			}(permutations[start:end])
		}

		go func() {
			wg.Wait()
			close(results)
		}()

		bestTime = math.MaxFloat64
		for res := range results {
			if res.Time < bestTime {
				bestTime = res.Time
				bestRoute = res.Route
			}
		}
	}

	var routeNames []string
	for _, loc := range bestRoute {
		routeNames = append(routeNames, loc.Name)
	}

	return routeNames, bestTime, penalty
}
