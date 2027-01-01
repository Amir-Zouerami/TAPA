package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type exampleListInput struct {
	workspaceArg
	RequestID string `json:"requestId" jsonschema:"Request ID"`
}

type exampleSaveInput struct {
	workspaceArg
	RequestID   string    `json:"requestId" jsonschema:"Request ID"`
	Name        string    `json:"name" jsonschema:"Example label"`
	StatusCode  int       `json:"statusCode,omitempty" jsonschema:"HTTP status code"`
	StatusText  string    `json:"statusText,omitempty" jsonschema:"HTTP status text, such as OK"`
	ContentType string    `json:"contentType,omitempty" jsonschema:"Response content type"`
	Headers     []kvInput `json:"headers,omitempty" jsonschema:"Response headers"`
	Body        string    `json:"body,omitempty" jsonschema:"Response body text"`
}

func exampleCommands() []Command {
	return []Command{
		Define("examples_list",
			"List saved response examples for a request (secrets redacted).",
			`{"requestId":"req-123"}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in exampleListInput) ([]domain.RequestExample, error) {
				if strings.TrimSpace(in.RequestID) == "" {
					return nil, usageErrorf("requestId is required")
				}

				snap, err := r.svc.GetWorkspaceSnapshot(ctx)
				if err != nil {
					return nil, err
				}

				out := make([]domain.RequestExample, 0)
				for _, ex := range snap.Examples {
					if ex.RequestID == in.RequestID {
						out = append(out, redact.ScrubExample(ex))
					}
				}

				return out, nil
			},
		),
		Define("examples_save",
			"Save a response example attached to a request.",
			`{"requestId":"req-123","name":"200 OK","statusCode":200,"body":"{\"ok\":true}"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in exampleSaveInput) (domain.RequestExample, error) {
				if strings.TrimSpace(in.RequestID) == "" || strings.TrimSpace(in.Name) == "" {
					return domain.RequestExample{}, usageErrorf("requestId and name are required")
				}

				saved, err := r.svc.SaveExample(ctx, domain.RequestExample{
					ID:          domain.NewID("ex-"),
					RequestID:   in.RequestID,
					Name:        in.Name,
					StatusCode:  in.StatusCode,
					StatusText:  in.StatusText,
					ContentType: in.ContentType,
					Headers:     kvFromInput(in.Headers),
					Body:        in.Body,
				})
				if err != nil {
					return domain.RequestExample{}, err
				}

				return redact.ScrubExample(saved), nil
			},
		),
		Define("examples_delete",
			"Delete a saved response example by ID.",
			`{"id":"ex-123"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
				if strings.TrimSpace(in.ID) == "" {
					return deletedOutput{}, usageErrorf("id is required")
				}

				if err := r.svc.DeleteExample(ctx, in.ID); err != nil {
					return deletedOutput{}, err
				}

				return deletedOutput{Deleted: in.ID}, nil
			},
		),
	}
}
