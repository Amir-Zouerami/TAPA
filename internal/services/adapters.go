package services

import "github.com/Amir-Zouerami/TAPA/internal/ports"

// Adapters is the set of capability adapters the services use through ports. The composition
// root (internal/wiring) builds it; services never construct concrete adapters themselves.
type Adapters struct {
	Realtime    ports.Realtime
	MockServer  ports.MockServer
	Capture     ports.CaptureProxy
	GRPC        ports.GRPCClient
	Schematica  ports.SchematicaClient
	BYOB        ports.BYOBSync
	Secrets     ports.ExternalSecrets
	Interchange ports.Interchange
	Tools       ports.HTTPTools
	Storage     ports.StorageProbe
	Updates     ports.UpdateChecker
}
