package domain

import "time"

// CapturedTrafficEntry represents an HTTP request/response observed by TAPA's local capture proxy.
type CapturedTrafficEntry struct {
	ID         string     `json:"id"`
	Method     HTTPMethod `json:"method"`
	URL        string     `json:"url"`
	Headers    []KeyValue `json:"headers"`
	Body       string     `json:"body"`
	StatusCode int        `json:"statusCode"`
	DurationMs float64    `json:"durationMs"`
	SizeBytes  int64      `json:"sizeBytes"`
	CapturedAt time.Time  `json:"capturedAt"`
}

// CaptureProxyStatus reports whether the local capture proxy is listening and its recent traffic log.
type CaptureProxyStatus struct {
	Running bool                   `json:"running"`
	Port    int                    `json:"port"`
	BaseURL string                 `json:"baseUrl"`
	Entries []CapturedTrafficEntry `json:"entries"`
}
