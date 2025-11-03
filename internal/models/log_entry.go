package models

import "time"

type LogEntry struct {
	ID        string
	Timestamp time.Time
	Level     string
	Service   string
	Message   string
	Metadata  map[string]string
}

type LogEntryRequest struct {
	Level    string            `json:"level"`
	Service  string            `json:"service"`
	Message  string            `json:"message"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type LogEntryResponse struct {
	ID        string            `json:"id"`
	Timestamp string            `json:"timestamp"`
	Level     string            `json:"level"`
	Service   string            `json:"service"`
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

type LogStats struct {
	TotalLogs int                `json:"total_logs"`
	ByLevel   map[string]int     `json:"by_level"`
	ByService map[string]int     `json:"by_service"`
	ErrorRate float64            `json:"error_rate"`
	TimeRange TimeRange          `json:"time_range"`
}

type TimeRange struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

