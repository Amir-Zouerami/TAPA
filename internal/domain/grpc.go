package domain

import "time"

// GRPCMethodInfo summarizes a discoverable gRPC service method and its sample JSON input.
type GRPCMethodInfo struct {
	Service         string `json:"service"`
	Method          string `json:"method"`
	FullMethod      string `json:"fullMethod"`
	SampleInputJSON string `json:"sampleInputJson"`
	ClientStreaming bool   `json:"clientStreaming"`
	ServerStreaming bool   `json:"serverStreaming"`
}

// GRPCInvokeRequest configures a unary gRPC call via server reflection or .proto schema.
type GRPCInvokeRequest struct {
	Target        string     `json:"target"`
	ProtoContent  string     `json:"protoContent,omitempty"`
	ServiceMethod string     `json:"serviceMethod"` // e.g. "pkg.Greeter/SayHello"
	RequestJSON   string     `json:"requestJson"`
	Metadata      []KeyValue `json:"metadata"`
	UseTLS        bool       `json:"useTls"`
	InsecureTLS   bool       `json:"insecureTls"`
	TimeoutMs     int        `json:"timeoutMs"`
	ProxyOff      bool       `json:"-"`
	ProxyURL      string     `json:"-"`
	ProxyBypass   string     `json:"-"`
}

// GRPCInvokeResult captures a gRPC unary response payload, trailing/header metadata, and status.
type GRPCInvokeResult struct {
	StatusCode      string     `json:"statusCode"`
	ResponseJSON    string     `json:"responseJson"`
	ResponseHeaders []KeyValue `json:"responseHeaders"`
	DurationMs      float64    `json:"durationMs"`
	Error           string     `json:"error,omitempty"`
}

// SchematicaNote represents an endpoint comment/note stored on a Schematica instance.
type SchematicaNote struct {
	ID        string    `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}
