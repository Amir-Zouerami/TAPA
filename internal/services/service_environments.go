package services

import (
	"context"
	"fmt"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// SaveEnvironment creates or updates an environment. Secret variables move to the keychain; the
// save is serialized with script-driven updates so concurrent writers cannot drop each other's changes.
func (s *WorkspaceDataService) SaveEnvironment(ctx context.Context, env domain.Environment) (domain.Environment, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	return s.saveEnvironmentLocked(ctx, env)
}

// saveEnvironmentLocked is SaveEnvironment for callers that already hold writeMu.
func (s *core) saveEnvironmentLocked(ctx context.Context, env domain.Environment) (domain.Environment, error) {
	if env.ID == "" {
		env.ID = newID("env-")
	}

	prev, err := s.lookupEnvironment(ctx, env.ID)
	if err != nil {
		return domain.Environment{}, err
	}

	saved, err := withSecretTx(ctx, s.vlt(ctx),
		func(tx *secretTx) error { return tx.sealEnvironment(ctx, prev, &env) },
		func() (domain.Environment, error) { return s.ws(ctx).SaveEnvironment(ctx, env) },
	)
	if err == nil {
		s.emitChange(domain.TopicEnvironments, saved.ID, "saved")
	}

	return saved, err
}

func (s *core) lookupEnvironment(ctx context.Context, id string) (*domain.Environment, error) {
	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return nil, err
	}

	found, ok := findByID(envs, id, func(e *domain.Environment) string { return e.ID })
	if !ok {
		return nil, nil
	}

	return &found, nil
}

// DeleteEnvironment removes an environment and, once the database delete succeeded, its keychain secrets.
func (s *WorkspaceDataService) DeleteEnvironment(ctx context.Context, id string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	prev, err := s.lookupEnvironment(ctx, id)
	if err != nil {
		return err
	}

	if err := s.ws(ctx).DeleteEnvironment(ctx, id); err != nil {
		return err
	}

	if prev != nil {
		tx := s.vlt(ctx).begin()
		tx.releaseAll(envSecretSlots(prev))
		tx.commit(ctx)
	}

	s.emitChange(domain.TopicEnvironments, id, "deleted")

	return nil
}

// RevealEnvironmentSecret returns the keychain value of a secret environment variable.
func (s *WorkspaceDataService) RevealEnvironmentSecret(ctx context.Context, envID string, key string) (string, error) {
	v := s.vlt(ctx)
	if !v.available() {
		return "", fmt.Errorf("secret store is not configured")
	}

	return v.fetch(ctx, fmt.Sprintf("variable %q", key), envSecretKey(envID, key))
}

// ImportDotEnv parses a .env file into an environment. With an existing envID the parsed keys are
// merged onto that environment's variables so unmentioned rows and secrets survive.
func (s *WorkspaceDataService) ImportDotEnv(ctx context.Context, envID string, envName string, rawDotEnv string) (domain.Environment, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	parsed := s.interchange.ParseDotEnv(rawDotEnv)
	env := domain.Environment{ID: envID, Name: envName, Variables: parsed}

	if envID != "" {
		existing, err := s.lookupEnvironment(ctx, envID)
		if err != nil {
			return domain.Environment{}, err
		}

		if existing != nil {
			env.IsGlobal = existing.IsGlobal
			if env.Name == "" {
				env.Name = existing.Name
			}

			env.Variables = mergeDotEnvVariables(existing.Variables, parsed)
		}
	}

	return s.saveEnvironmentLocked(ctx, env)
}

// mergeDotEnvVariables overlays parsed values on existing variables by key and appends new keys.
func mergeDotEnvVariables(existing, parsed []domain.KeyValue) []domain.KeyValue {
	merged := cloneKVs(existing)

	idxByKey := make(map[string]int, len(merged))
	for idx, v := range merged {
		idxByKey[v.Key] = idx
	}

	for _, pv := range parsed {
		idx, ok := idxByKey[pv.Key]
		if !ok {
			merged = append(merged, pv)
			idxByKey[pv.Key] = len(merged) - 1
			continue
		}

		merged[idx].Value = pv.Value
		merged[idx].Enabled = true
	}

	return merged
}

// ExportDotEnv renders an environment as a .env file. With includeSecrets the keychain values are
// filled in; a secret that is missing from the keychain is an error rather than a silent placeholder.
func (s *WorkspaceDataService) ExportDotEnv(ctx context.Context, envID string, includeSecrets bool) (string, error) {
	env, err := s.lookupEnvironment(ctx, envID)
	if err != nil {
		return "", err
	}

	if env == nil {
		return "", fmt.Errorf("environment %q not found", envID)
	}

	if !includeSecrets {
		return s.interchange.ExportDotEnv(*env, false), nil
	}

	resolved := *env
	resolved.Variables = cloneKVs(env.Variables)

	for i := range resolved.Variables {
		v := &resolved.Variables[i]
		if !v.IsSecret || v.Value != domain.KeychainPlaceholder || v.Key == "" {
			continue
		}

		sec, err := s.vlt(ctx).fetch(ctx, fmt.Sprintf("variable %q", v.Key), envSecretKey(env.ID, v.Key))
		if err != nil {
			return "", err
		}

		v.Value = sec
	}

	return s.interchange.ExportDotEnv(resolved, true), nil
}

// ClearExternalSecretCache forgets cached Vault / 1Password / AWS secrets so rotated values are re-fetched.
func (s *WorkspaceDataService) ClearExternalSecretCache() {
	s.extSecrets.ClearCache()
}
