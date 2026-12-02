package commands

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Error kinds map directly to stable CLI exit codes (2=usage, 3=policy).
const (
	ExitOK     = 0
	ExitError  = 1
	ExitUsage  = 2
	ExitPolicy = 3
)

// UsageError reports missing or invalid command arguments with a hint on how to fix the call.
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string { return e.Message }

// PolicyError reports a command blocked by the kill switch or a missing scope, explaining what
// setting to enable.
type PolicyError struct {
	Message string
}

func (e *PolicyError) Error() string { return e.Message }

// CallContext identifies the caller and session constraints for one registry invocation.
type CallContext struct {
	ClientName string
}

// ContentProvider supplies read-only reference text (Guide markdown and Tapa typings) for
// commands and MCP resources.
type ContentProvider interface {
	Guide() string
	Typings() string
}

// Command is one typed operation shared by the MCP server and the CLI.
type Command struct {
	Name         string
	Description  string
	Example      string
	Scope        domain.AgentScope
	ReadOnly     bool
	Destructive  bool
	Idempotent   bool
	InputSchema  map[string]any
	OutputSchema map[string]any
	Handler      func(ctx context.Context, r *Registry, call CallContext, rawArgs json.RawMessage) (any, error)
}

// FullDescription appends the usage example so models see how to call the tool without guessing.
func (c Command) FullDescription() string {
	if c.Example == "" {
		return c.Description
	}

	return c.Description + " Example: " + c.Example
}

func usageErrorf(format string, args ...any) error {
	return &UsageError{Message: fmt.Sprintf(format, args...)}
}

func policyErrorf(format string, args ...any) error {
	return &PolicyError{Message: fmt.Sprintf(format, args...)}
}
