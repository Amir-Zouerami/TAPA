package importers

import (
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// ParseDotEnv parses a .env file into KeyValue variables (marking token/secret/key/pass names as secret).
func ParseDotEnv(raw string) []domain.KeyValue {
	lines := strings.Split(raw, "\n")
	var out []domain.KeyValue
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}

		trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "export "))
		k, v, ok := strings.Cut(trimmed, "=")
		if !ok {
			continue
		}

		key := strings.TrimSpace(k)
		val := strings.Trim(strings.TrimSpace(v), `"'`)
		// Never import redaction or keychain placeholders back as real secret values.
		if val == domain.RedactedPlaceholder || val == domain.KeychainPlaceholder || val == "•••REDACTED•••" {
			continue
		}
		lower := strings.ToLower(key)
		isSecret := strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "password") || strings.Contains(lower, "api_key")
		out = append(out, domain.KeyValue{
			ID:       domain.NewID("env-"),
			Key:      key,
			Value:    val,
			Enabled:  true,
			IsSecret: isSecret,
		})
	}

	return out
}

// ExportDotEnv formats Environment variables as .env lines (redacting secrets unless includeSecrets is true).
func ExportDotEnv(env domain.Environment, includeSecrets bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# TAPA Environment: %s\n", env.Name)
	for _, v := range env.Variables {
		if !v.Enabled || strings.TrimSpace(v.Key) == "" {
			continue
		}

		val := v.Value
		if v.IsSecret && !includeSecrets {
			val = "***REDACTED***"
		}

		fmt.Fprintf(&b, "%s=%s\n", v.Key, val)
	}

	return b.String()
}
