package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// Executor runs agent commands. The command registry is the usual one; the stdio server can also
// hand the calls to a running desktop app.
type Executor interface {
	Commands() []commands.Command
	Execute(ctx context.Context, call commands.CallContext, name string, rawArgs json.RawMessage) (any, error)
}

// Server wraps the official MCP Go SDK server backed by TAPA's single command registry.
type Server struct {
	inner      *sdkmcp.Server
	registry   Executor
	clientName string
}

// NewServer constructs an MCP server with tools generated from registry, read-only resources,
// and helper prompts. Tool handlers forward the request context so cancellations abort HTTP calls.
func NewServer(registry Executor, clientName string) *Server {
	if strings.TrimSpace(clientName) == "" {
		clientName = "mcp-client"
	}

	inner := sdkmcp.NewServer(&sdkmcp.Implementation{
		Name:    "tapa-mcp",
		Version: domain.Version,
	}, nil)

	s := &Server{
		inner:      inner,
		registry:   registry,
		clientName: clientName,
	}

	s.registerTools()
	s.registerResources()
	s.registerPrompts()

	return s
}

// SDK returns the underlying official MCP SDK server (for streamable HTTP or in-memory tests).
func (s *Server) SDK() *sdkmcp.Server { return s.inner }

// ServeStdio runs the MCP server over standard input and output until EOF or context cancellation.
func (s *Server) ServeStdio(ctx context.Context) error {
	return s.inner.Run(ctx, &sdkmcp.StdioTransport{})
}

func sessionClientName(fallback string, session *sdkmcp.ServerSession) string {
	if session != nil {
		if init := session.InitializeParams(); init != nil && init.ClientInfo != nil && strings.TrimSpace(init.ClientInfo.Name) != "" {
			return strings.TrimSpace(init.ClientInfo.Name)
		}
	}

	return fallback
}

func (s *Server) registerTools() {
	for _, cmd := range s.registry.Commands() {
		c := cmd
		destructive := c.Destructive

		schema := c.InputSchema
		if schema == nil {
			schema = map[string]any{"type": "object", "properties": map[string]any{}}
		}

		var outputSchema map[string]any
		if c.OutputSchema != nil && c.OutputSchema["type"] == "object" {
			outputSchema = c.OutputSchema
		}

		tool := &sdkmcp.Tool{
			Name:         c.Name,
			Description:  c.FullDescription(),
			InputSchema:  schema,
			OutputSchema: outputSchema,
			Annotations: &sdkmcp.ToolAnnotations{
				ReadOnlyHint:    c.ReadOnly,
				DestructiveHint: &destructive,
				IdempotentHint:  c.Idempotent,
			},
		}

		s.inner.AddTool(tool, func(ctx context.Context, req *sdkmcp.CallToolRequest) (*sdkmcp.CallToolResult, error) {
			client := sessionClientName(s.clientName, req.Session)

			var rawArgs json.RawMessage
			if req.Params != nil && len(req.Params.Arguments) > 0 {
				rawArgs = json.RawMessage(req.Params.Arguments)
			} else {
				rawArgs = json.RawMessage("{}")
			}

			result, err := s.registry.Execute(ctx, commands.CallContext{ClientName: client}, c.Name, rawArgs)
			if err != nil {
				return &sdkmcp.CallToolResult{
					IsError: true,
					Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: redact.ScrubText(err.Error())}},
				}, nil
			}

			encoded, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return &sdkmcp.CallToolResult{
					IsError: true,
					Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: fmt.Sprintf("marshal result: %v", err)}},
				}, nil
			}

			res := &sdkmcp.CallToolResult{
				Content: []sdkmcp.Content{&sdkmcp.TextContent{Text: string(encoded)}},
			}

			// Populate StructuredContent when the marshaled result is a JSON object.
			var obj map[string]any
			if len(encoded) > 0 && encoded[0] == '{' && json.Unmarshal(encoded, &obj) == nil {
				res.StructuredContent = obj
			}

			return res, nil
		})
	}
}

func (s *Server) registerResources() {
	resources := []struct {
		uri  string
		name string
		desc string
		mime string
		cmd  string
		raw  bool
	}{
		{"tapa://collections", "Collections", "Workspace collections with secrets redacted", "application/json", "collections_list", false},
		{"tapa://environments", "Environments", "Workspace environments with secret variables masked", "application/json", "environments_list", false},
		{"tapa://guide", "TAPA Guide", "Offline documentation for TAPA features and agent safety", "text/markdown", "guide_get", true},
		{"tapa://typings", "Tapa Typings", "TypeScript declarations for the Tapa scripting API", "text/plain", "typings_get", true},
	}

	for _, r := range resources {
		spec := r
		s.inner.AddResource(&sdkmcp.Resource{
			URI:         spec.uri,
			Name:        spec.name,
			Description: spec.desc,
			MIMEType:    spec.mime,
		}, func(ctx context.Context, req *sdkmcp.ReadResourceRequest) (*sdkmcp.ReadResourceResult, error) {
			data, err := s.registry.Execute(ctx, commands.CallContext{ClientName: sessionClientName(s.clientName, req.Session)}, spec.cmd, json.RawMessage("{}"))
			if err != nil {
				return nil, errors.New(redact.ScrubText(err.Error()))
			}

			var (
				text  string
				found bool
			)
			if spec.raw {
				switch v := data.(type) {
				case map[string]any:
					if content, ok := v["content"].(string); ok {
						text = content
						found = true
					}
				default:
					if raw, err := json.Marshal(data); err == nil {
						var m struct {
							Content *string `json:"content"`
						}
						if json.Unmarshal(raw, &m) == nil && m.Content != nil {
							text = *m.Content
							found = true
						}
					}
				}
			}

			if !found {
				encoded, err := json.MarshalIndent(data, "", "  ")
				if err != nil {
					return nil, err
				}
				text = string(encoded)
			}

			return &sdkmcp.ReadResourceResult{
				Contents: []*sdkmcp.ResourceContents{
					{URI: spec.uri, MIMEType: spec.mime, Text: text},
				},
			}, nil
		})
	}
}

func (s *Server) registerPrompts() {
	s.inner.AddPrompt(&sdkmcp.Prompt{
		Name:        "write_tests_for_response",
		Description: "Generate Tapa.test / Tapa.expect assertions for an HTTP response body.",
		Arguments: []*sdkmcp.PromptArgument{
			{Name: "method", Description: "HTTP method", Required: true},
			{Name: "url", Description: "Request URL", Required: true},
			{Name: "responseBody", Description: "Sample JSON response body", Required: true},
		},
	}, func(_ context.Context, req *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		args := map[string]string{}
		if req.Params != nil && req.Params.Arguments != nil {
			args = req.Params.Arguments
		}

		text := fmt.Sprintf(
			"Write TAPA test script assertions using Tapa.test and Tapa.expect for %s %s.\nSample response body:\n%s",
			args["method"],
			args["url"],
			args["responseBody"],
		)

		return &sdkmcp.GetPromptResult{
			Description: "Generate Tapa.test / Tapa.expect assertions",
			Messages: []*sdkmcp.PromptMessage{
				{Role: "user", Content: &sdkmcp.TextContent{Text: text}},
			},
		}, nil
	})

	s.inner.AddPrompt(&sdkmcp.Prompt{
		Name:        "explain_failure",
		Description: "Explain why a Tapa assertion failed and suggest a fix.",
		Arguments: []*sdkmcp.PromptArgument{
			{Name: "assertionName", Description: "Name of the failed test", Required: true},
			{Name: "expected", Description: "Expected value", Required: false},
			{Name: "actual", Description: "Actual received value", Required: false},
			{Name: "diff", Description: "Unified diff text", Required: false},
		},
	}, func(_ context.Context, req *sdkmcp.GetPromptRequest) (*sdkmcp.GetPromptResult, error) {
		args := map[string]string{}
		if req.Params != nil && req.Params.Arguments != nil {
			args = req.Params.Arguments
		}

		text := fmt.Sprintf(
			"Explain why the TAPA test %q failed and suggest how to fix the request or assertion.\nExpected: %s\nActual: %s\nDiff:\n%s",
			args["assertionName"],
			args["expected"],
			args["actual"],
			args["diff"],
		)

		return &sdkmcp.GetPromptResult{
			Description: "Explain a failed TAPA assertion",
			Messages: []*sdkmcp.PromptMessage{
				{Role: "user", Content: &sdkmcp.TextContent{Text: text}},
			},
		}, nil
	})
}
