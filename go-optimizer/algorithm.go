package main

import (
	"math"
)

// CalculatePenalty computes a time multiplier based on weather conditions and traffic.
func CalculatePenalty(weather string, hour, dayOfWeek int) float64 {
	multiplier := 1.0
	if weather == "Rain" {
		multiplier += 0.2
	} else if weather == "Snow" {
		multiplier += 0.4
	}
	isRushHour := (hour >= 8 && hour <= 10) || (hour >= 16 && hour <= 20)
	if isRushHour {
		multiplier += 0.3
	}
	if dayOfWeek == 5 && hour >= 16 && hour <= 21 {
		multiplier += 0.4
	}
	return multiplier
}

// Distance calculates the Euclidean distance between two locations scaled by a constant factor.
func Distance(a, b Location) float64 {
	dx := a.Lat - b.Lat
	dy := a.Lon - b.Lon
	return math.Sqrt(dx*dx+dy*dy) * 1.5
}

// EvaluateRoute calculates the total travel time for a given sequence of locations.
func EvaluateRoute(route []Location, penalty float64) float64 {
	totalTime := 0.0
	for i := 0; i < len(route)-1; i++ {
		totalTime += Distance(route[i], route[i+1]) * penalty
	}
	return totalTime
}

// Permute generates all possible permutations of a given slice of locations.
func Permute(arr []Location) [][]Location {
	var helper func([]Location, int)
	var res [][]Location
	helper = func(arr []Location, n int) {
		if n == 1 {
			tmp := make([]Location, len(arr))
			copy(tmp, arr)
			res = append(res, tmp)
		} else {
			for i := 0; i < n; i++ {
				helper(arr, n-1)
				if n%2 == 1 {
					arr[0], arr[n-1] = arr[n-1], arr[0]
				} else {
					arr[i], arr[n-1] = arr[n-1], arr[i]
				}
			}
		}
	}
	helper(arr, len(arr))
	return res
}
