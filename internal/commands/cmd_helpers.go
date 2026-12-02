package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

const maxAgentBodyBytes = 64 * 1024

// workspaceArg is embedded in command inputs so agents can target a workspace explicitly.
type workspaceArg struct {
	WorkspaceID string `json:"workspaceId,omitempty" jsonschema:"Optional workspace ID (defaults to the active/last-opened workspace)"`
}

type idInput struct {
	workspaceArg
	ID string `json:"id" jsonschema:"Entity ID"`
}

type deletedOutput struct {
	Deleted string `json:"deleted"`
}

type executionOutput struct {
	StatusCode   int                 `json:"statusCode"`
	StatusText   string              `json:"statusText"`
	Protocol     string              `json:"protocol"`
	ContentType  string              `json:"contentType"`
	Headers      []domain.KeyValue   `json:"headers"`
	Cookies      []domain.KeyValue   `json:"cookies"`
	TotalMs      float64             `json:"totalMs"`
	SizeBytes    int64               `json:"sizeBytes"`
	ProxyUsed    string              `json:"proxyUsed,omitempty"`
	Body         string              `json:"body"`
	Truncated    bool                `json:"truncated"`
	ScriptOutput domain.ScriptOutput `json:"scriptOutput"`
}

func maskEnvironment(e domain.Environment) domain.Environment {
	e.Variables = redact.ScrubVariables(e.Variables)
	return e
}

func resolveEnvIDByNameOrID(ctx context.Context, r *Registry, query string) string {
	q := strings.TrimSpace(query)
	if q == "" {
		return ""
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return q
	}

	for _, e := range snap.Environments {
		if e.ID == q || strings.EqualFold(e.Name, q) {
			return e.ID
		}
	}

	return q
}

func resolveCollectionID(ctx context.Context, r *Registry, query string) (string, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return "", usageErrorf("collectionId is required; call collections_list first to find a valid ID")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return "", err
	}

	for _, c := range snap.Collections {
		if c.ID == q || strings.EqualFold(c.Name, q) {
			return c.ID, nil
		}
	}

	return "", fmt.Errorf("collection %q not found; call collections_list to see available collections", q)
}

func capExecutionResult(res domain.ExecutionResult) executionOutput {
	scrubbed := redact.ScrubExecutionResult(res)
	body := scrubbed.Body
	truncated := len(body) > maxAgentBodyBytes
	if truncated {
		body = body[:maxAgentBodyBytes]
	}

	return executionOutput{
		StatusCode:   scrubbed.StatusCode,
		StatusText:   scrubbed.StatusText,
		Protocol:     scrubbed.Protocol,
		ContentType:  scrubbed.ContentType,
		Headers:      scrubbed.Headers,
		Cookies:      scrubbed.Cookies,
		TotalMs:      scrubbed.Timing.TotalMs,
		SizeBytes:    scrubbed.SizeBytes,
		ProxyUsed:    scrubbed.ProxyUsed,
		Body:         body,
		Truncated:    truncated || scrubbed.BodyTruncated,
		ScriptOutput: scrubbed.ScriptOutput,
	}
}

func buildCommands() []Command {
	var all []Command
	all = append(all, workspaceCommands()...)
	all = append(all, collectionCommands()...)
	all = append(all, folderCommands()...)
	all = append(all, requestCommands()...)
	all = append(all, exampleCommands()...)
	all = append(all, environmentCommands()...)
	all = append(all, historyCommands()...)
	all = append(all, loadtestCommands()...)
	all = append(all, importCommands()...)
	all = append(all, settingsCommands()...)
	all = append(all, contentCommands()...)
	return all
}
