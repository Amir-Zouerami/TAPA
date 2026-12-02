package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type envCreateInput struct {
	workspaceArg
	ID        string            `json:"id,omitempty" jsonschema:"Optional environment ID"`
	Name      string            `json:"name" jsonschema:"Environment name"`
	IsGlobal  bool              `json:"isGlobal,omitempty" jsonschema:"Whether this is a global environment"`
	Variables []domain.KeyValue `json:"variables,omitempty" jsonschema:"Optional variable array"`
}

type envUpdateInput struct {
	workspaceArg
	ID        string            `json:"id" jsonschema:"Environment ID"`
	Name      *string           `json:"name,omitempty" jsonschema:"Environment name"`
	Variables []domain.KeyValue `json:"variables,omitempty" jsonschema:"Optional full variable array (redacted markers keep existing secrets)"`
}

type envSetVarInput struct {
	workspaceArg
	EnvironmentID string `json:"environmentId" jsonschema:"Environment ID or name"`
	Key           string `json:"key" jsonschema:"Variable key"`
	Value         string `json:"value" jsonschema:"Variable value"`
	IsSecret      bool   `json:"isSecret,omitempty" jsonschema:"Mark as secret (stored in OS keychain)"`
}

type envExportInput struct {
	workspaceArg
	EnvironmentID  string `json:"environmentId" jsonschema:"Environment ID or name"`
	IncludeSecrets bool   `json:"includeSecrets,omitempty" jsonschema:"Include plain secret values (requires secrets scope)"`
}

type envExportOutput struct {
	Format  string `json:"format"`
	Content string `json:"content"`
}

type envSecretInput struct {
	workspaceArg
	EnvironmentID string `json:"environmentId" jsonschema:"Environment ID or name"`
	Key           string `json:"key" jsonschema:"Secret variable key"`
}

type envSecretOutput struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func mergePreservingRedacted(prev, incoming []domain.KeyValue) []domain.KeyValue {
	prevByID := make(map[string]domain.KeyValue, len(prev))
	prevByKey := make(map[string]domain.KeyValue, len(prev))
	for _, p := range prev {
		if p.ID != "" {
			prevByID[p.ID] = p
		}
		if p.Key != "" {
			prevByKey[p.Key] = p
		}
	}

	merged := make([]domain.KeyValue, len(incoming))
	for i, item := range incoming {
		if item.Value == redact.Placeholder || item.Value == domain.KeychainPlaceholder {
			if p, ok := prevByID[item.ID]; ok && item.ID != "" {
				item.Value = p.Value
				item.IsSecret = p.IsSecret
			} else if p, ok := prevByKey[item.Key]; ok && item.Key != "" {
				item.Value = p.Value
				item.IsSecret = p.IsSecret
			} else {
				item.Value = ""
			}
		}
		merged[i] = item
	}

	return merged
}

func environmentCommands() []Command {
	return []Command{
		Define("environments_list", "List all environments and their variables (secret values are always masked).", `{}`, domain.AgentScopeRead, handleEnvsList),
		Define("environments_get", "Get one environment by ID or name (secret values are always masked).", `{"id":"staging"}`, domain.AgentScopeRead, handleEnvsGet),
		Define("environments_create", "Create a new environment.", `{"name":"Staging"}`, domain.AgentScopeEdit, handleEnvsCreate),
		Define("environments_update", "Rename an environment or replace its variable list (redacted markers keep existing secrets).", `{"id":"env-1","name":"Staging US"}`, domain.AgentScopeEdit, handleEnvsUpdate),
		Define("environments_delete", "Delete an environment by ID.", `{"id":"env-old"}`, domain.AgentScopeEdit, handleEnvsDelete),
		Define("environments_set_variable", "Add or update one variable in an environment without exposing existing secrets.", `{"environmentId":"staging","key":"baseUrl","value":"https://staging.example.com"}`, domain.AgentScopeEdit, handleEnvsSetVar),
		Define("environments_export", "Export an environment as .env text (secrets are redacted unless includeSecrets is true and the secrets scope is enabled).", `{"environmentId":"staging","includeSecrets":false}`, domain.AgentScopeRead, handleEnvsExport),
		Define("environments_reveal_secret", "Read a single secret value from an environment (requires the secrets scope).", `{"environmentId":"staging","key":"apiKey"}`, domain.AgentScopeSecrets, handleEnvsRevealSecret),
	}
}

func handleEnvsList(ctx context.Context, r *Registry, _ CallContext, _ workspaceArg) ([]domain.Environment, error) {
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]domain.Environment, 0, len(snap.Environments))
	for _, e := range snap.Environments {
		out = append(out, maskEnvironment(e))
	}

	return out, nil
}

func handleEnvsGet(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.Environment, error) {
	id := resolveEnvIDByNameOrID(ctx, r, in.ID)
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Environment{}, err
	}

	for _, e := range snap.Environments {
		if e.ID == id {
			return maskEnvironment(e), nil
		}
	}

	return domain.Environment{}, fmt.Errorf("environment %q not found; call environments_list to see valid IDs", in.ID)
}

func handleEnvsCreate(ctx context.Context, r *Registry, _ CallContext, in envCreateInput) (domain.Environment, error) {
	if strings.TrimSpace(in.Name) == "" {
		return domain.Environment{}, usageErrorf("name is required")
	}

	id := strings.TrimSpace(in.ID)
	if id == "" {
		id = domain.NewID("env-")
	}

	saved, err := r.svc.SaveEnvironment(ctx, domain.Environment{
		ID:        id,
		Name:      in.Name,
		IsGlobal:  in.IsGlobal,
		Variables: in.Variables,
	})
	if err != nil {
		return domain.Environment{}, err
	}

	return maskEnvironment(saved), nil
}

func handleEnvsUpdate(ctx context.Context, r *Registry, _ CallContext, in envUpdateInput) (domain.Environment, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Environment{}, usageErrorf("id is required")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Environment{}, err
	}

	for _, e := range snap.Environments {
		if e.ID != in.ID {
			continue
		}
		if in.Name != nil && strings.TrimSpace(*in.Name) != "" {
			e.Name = *in.Name
		}
		if in.Variables != nil {
			e.Variables = mergePreservingRedacted(e.Variables, in.Variables)
		}

		saved, err := r.svc.SaveEnvironment(ctx, e)
		if err != nil {
			return domain.Environment{}, err
		}

		return maskEnvironment(saved), nil
	}

	return domain.Environment{}, fmt.Errorf("environment %q not found", in.ID)
}

func handleEnvsDelete(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
	if strings.TrimSpace(in.ID) == "" {
		return deletedOutput{}, usageErrorf("id is required")
	}

	if err := r.svc.DeleteEnvironment(ctx, in.ID); err != nil {
		return deletedOutput{}, err
	}

	return deletedOutput{Deleted: in.ID}, nil
}

func upsertEnvVar(vars []domain.KeyValue, in envSetVarInput) []domain.KeyValue {
	isSecret := in.IsSecret || redact.IsSensitiveName(in.Key)
	for i := range vars {
		if vars[i].Key == in.Key {
			vars[i].Value = in.Value
			vars[i].Enabled = true
			if isSecret {
				vars[i].IsSecret = true
			}
			return vars
		}
	}

	return append(vars, domain.KeyValue{
		ID:       domain.NewID("var-"),
		Key:      in.Key,
		Value:    in.Value,
		Enabled:  true,
		IsSecret: isSecret,
	})
}

func handleEnvsSetVar(ctx context.Context, r *Registry, _ CallContext, in envSetVarInput) (domain.Environment, error) {
	if strings.TrimSpace(in.EnvironmentID) == "" || strings.TrimSpace(in.Key) == "" {
		return domain.Environment{}, usageErrorf("environmentId and key are required")
	}
	if in.Value == redact.Placeholder || in.Value == domain.KeychainPlaceholder {
		return domain.Environment{}, usageErrorf("refusing to store the redaction placeholder as a variable value; omit the call or pass a real value")
	}

	envID := resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID)
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Environment{}, err
	}

	for _, e := range snap.Environments {
		if e.ID != envID {
			continue
		}
		e.Variables = upsertEnvVar(e.Variables, in)

		saved, err := r.svc.SaveEnvironment(ctx, e)
		if err != nil {
			return domain.Environment{}, err
		}

		return maskEnvironment(saved), nil
	}

	return domain.Environment{}, fmt.Errorf("environment %q not found", in.EnvironmentID)
}

func handleEnvsExport(ctx context.Context, r *Registry, _ CallContext, in envExportInput) (envExportOutput, error) {
	if in.IncludeSecrets {
		cfg, err := r.svc.GetSettings(ctx)
		if err != nil {
			return envExportOutput{}, err
		}
		if !cfg.Agent.AllowsScope(domain.AgentScopeSecrets) {
			return envExportOutput{}, policyErrorf("exporting plain secrets requires the \"secrets\" scope; enable it in Settings > Agents (MCP) or set includeSecrets to false")
		}
	}

	envID := resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID)
	text, err := r.svc.ExportDotEnv(ctx, envID, in.IncludeSecrets)
	if err != nil {
		return envExportOutput{}, err
	}

	return envExportOutput{Format: "dotenv", Content: text}, nil
}

func handleEnvsRevealSecret(ctx context.Context, r *Registry, _ CallContext, in envSecretInput) (envSecretOutput, error) {
	if strings.TrimSpace(in.EnvironmentID) == "" || strings.TrimSpace(in.Key) == "" {
		return envSecretOutput{}, usageErrorf("environmentId and key are required")
	}

	val, err := r.svc.RevealEnvironmentSecret(ctx, resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID), in.Key)
	if err != nil {
		return envSecretOutput{}, err
	}

	return envSecretOutput{Key: in.Key, Value: val}, nil
}
