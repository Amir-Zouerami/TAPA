package commands

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Empty is the input struct for commands that take no arguments.
type Empty struct{}

// Define constructs a typed Command whose input and output JSON Schemas are inferred from the Go
// types In and Out using jsonschema.For (the same schema library used by the official MCP Go SDK).
func Define[In any, Out any](
	name string,
	description string,
	example string,
	scope domain.AgentScope,
	handler func(ctx context.Context, r *Registry, call CallContext, in In) (Out, error),
) Command {
	return Command{
		Name:         name,
		Description:  description,
		Example:      example,
		Scope:        scope,
		InputSchema:  schemaFor[In](),
		OutputSchema: schemaFor[Out](),
		Handler: func(ctx context.Context, r *Registry, call CallContext, rawArgs json.RawMessage) (any, error) {
			var in In
			if len(strings.TrimSpace(string(rawArgs))) > 0 {
				dec := json.NewDecoder(strings.NewReader(string(rawArgs)))
				dec.DisallowUnknownFields()
				if err := dec.Decode(&in); err != nil {
					return nil, usageErrorf("invalid JSON arguments for %s: %v", name, err)
				}
				var trailing any
				if err := dec.Decode(&trailing); err != io.EOF {
					return nil, usageErrorf("invalid JSON arguments for %s: unexpected trailing content", name)
				}
			}

			return handler(ctx, r, call, in)
		},
	}
}

func schemaFor[T any]() map[string]any {
	s, err := jsonschema.For[T](&jsonschema.ForOptions{IgnoreInvalidTypes: true})
	if err != nil || s == nil {
		return map[string]any{"type": "object"}
	}

	raw, err := json.Marshal(s)
	if err != nil {
		return map[string]any{"type": "object"}
	}

	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		return map[string]any{"type": "object"}
	}

	return out
}
