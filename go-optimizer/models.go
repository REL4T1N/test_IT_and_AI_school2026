package main

type Location struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lon  float64 `json:"lon"`
}

type OptimizeRequest struct {
	Locations []Location `json:"locations"`
	Weather   string     `json:"weather"`     // "Clear", "Rain", "Snow"
	Hour      int        `json:"hour"`        // 0 - 23
	DayOfWeek int        `json:"day_of_week"` // 1 (Mon) - 7 (Sun)
}

type OptimizeResponse struct {
	Route          []string `json:"route"`
	TotalTimeH     float64  `json:"total_time_h"`
	ExecutionTime  string   `json:"execution_time"`
	TrafficPenalty float64  `json:"traffic_penalty_multiplier"`
}

type RouteResult struct {
	Time  float64
	Route []Location
}
