package commands

import (
	"context"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type contentOutput struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

func contentCommands() []Command {
	return []Command{
		Define("guide_get",
			"Read TAPA's offline Guide documentation text.",
			`{}`, domain.AgentScopeRead,
			func(_ context.Context, r *Registry, _ CallContext, _ Empty) (contentOutput, error) {
				return contentOutput{Format: "markdown", Content: r.Guide()}, nil
			},
		),
		Define("typings_get",
			"Read the TypeScript declarations for the Tapa scripting API.",
			`{}`, domain.AgentScopeRead,
			func(_ context.Context, r *Registry, _ CallContext, _ Empty) (contentOutput, error) {
				return contentOutput{Format: "typescript", Content: r.Typings()}, nil
			},
		),
	}
}
