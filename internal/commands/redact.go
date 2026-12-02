package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// returnsLiveData reports whether a command's output can echo values that came from the wire or
// from script output, which is where a resolved secret can reappear under any key name.
func returnsLiveData(cmd Command) bool {
	if cmd.Scope == domain.AgentScopeExecute {
		return true
	}

	return strings.HasPrefix(cmd.Name, "history_")
}

// knownSecretValues collects the stored values of every secret-flagged environment variable.
func (r *Registry) knownSecretValues(ctx context.Context) []string {
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return nil
	}

	var values []string
	for _, env := range snap.Environments {
		for _, v := range env.Variables {
			if !v.IsSecret {
				continue
			}

			val, err := r.svc.RevealEnvironmentSecret(ctx, env.ID, v.Key)
			if err != nil || val == "" {
				continue
			}

			values = append(values, val)
		}
	}

	return values
}

func (r *Registry) redactKnownSecrets(ctx context.Context, result any) any {
	return redact.KnownSecrets(result, r.knownSecretValues(ctx))
}
