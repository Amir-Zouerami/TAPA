package domain

import "time"

// RealtimeProtocol identifies a streaming transport protocol.
type RealtimeProtocol string

const (
	ProtocolWebSocket RealtimeProtocol = "websocket"
	ProtocolSSE       RealtimeProtocol = "sse"
	ProtocolMQTT      RealtimeProtocol = "mqtt"
	ProtocolSocketIO  RealtimeProtocol = "socketio"
)

// StreamDirection indicates whether a frame was sent, received, or a lifecycle event.
type StreamDirection string

const (
	DirIncoming StreamDirection = "incoming"
	DirOutgoing StreamDirection = "outgoing"
	DirSystem   StreamDirection = "system"
)

// StreamEvent represents a single WebSocket message, SSE event, or lifecycle transition.
type StreamEvent struct {
	ID        string           `json:"id"`
	SessionID string           `json:"sessionId"`
	Protocol  RealtimeProtocol `json:"protocol"`
	Direction StreamDirection  `json:"direction"`
	EventType string           `json:"eventType,omitempty"`
	Data      string           `json:"data"`
	Timestamp time.Time        `json:"timestamp"`
}

// StreamSession captures the live state and bounded message buffer of a realtime connection.
type StreamSession struct {
	ID         string           `json:"id"`
	Protocol   RealtimeProtocol `json:"protocol"`
	URL        string           `json:"url"`
	Connected  bool             `json:"connected"`
	EventCount int              `json:"eventCount"`
	StartedAt  time.Time        `json:"startedAt"`
	Error      string           `json:"error,omitempty"`
	Events     []StreamEvent    `json:"events"`
}

// MockRouteLog captures one incoming HTTP request handled by TAPA's local mock server.
type MockRouteLog struct {
	ID               string    `json:"id"`
	Method           string    `json:"method"`
	Path             string    `json:"path"`
	StatusCode       int       `json:"statusCode"`
	MatchedExampleID string    `json:"matchedExampleId,omitempty"`
	Timestamp        time.Time `json:"timestamp"`
}

// MockServerStatus describes the live state of TAPA's local HTTP mock server.
type MockServerStatus struct {
	Running    bool           `json:"running"`
	Port       int            `json:"port"`
	BaseURL    string         `json:"baseUrl"`
	RouteCount int            `json:"routeCount"`
	Logs       []MockRouteLog `json:"logs"`
}
