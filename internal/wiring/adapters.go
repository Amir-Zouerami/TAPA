// Package wiring is the composition root for the concrete adapters the services depend on
// through ports. Only entry points (the desktop app, the CLI) and tests import it.
package wiring

import (
	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/extsecrets"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/grpcx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/mockserver"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/proxycapture"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/realtime"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/schematica"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/toolkit"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/updates"
	"github.com/Amir-Zouerami/TAPA/internal/services"
)

// Adapters builds the production adapter set for services.NewSuite.
func Adapters() services.Adapters {
	return services.Adapters{
		Realtime:    realtime.NewManager(),
		MockServer:  mockserver.New(),
		Capture:     proxycapture.New(),
		GRPC:        grpcx.NewClient(),
		Schematica:  schematica.NewClient(),
		BYOB:        byobsync.NewClient(),
		Secrets:     extsecrets.NewResolver(),
		Interchange: toolkit.Interchange{},
		Tools:       toolkit.HTTPTools{},
		Storage:     toolkit.StorageProbe{},
		Updates:     updates.NewChecker(),
	}
}
