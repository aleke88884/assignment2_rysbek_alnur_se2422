package main

type Stats struct {
	TotalRequests    int            `json:"total_requests"`
	RequestsByMethod map[string]int `json:"requests_by_method"`
	ErrorCount       int            `json:"error_count"`
	DatabaseSize     int            `json:"database_size"`
	ServerUptime     string         `json:"server_uptime"`
}
