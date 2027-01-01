package commands

import (
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// kvInput is a header, parameter, cookie or variable as an agent writes it. Unlike the stored form
// it needs no ID and is enabled unless it says otherwise, so a plain {key, value} pair works.
type kvInput struct {
	ID          string `json:"id,omitempty" jsonschema:"ID of an existing item; needed only to keep its redacted secret value"`
	Key         string `json:"key" jsonschema:"Name"`
	Value       string `json:"value" jsonschema:"Value; send the redaction marker back unchanged to keep an existing secret"`
	Enabled     *bool  `json:"enabled,omitempty" jsonschema:"Whether the item is used; defaults to true"`
	IsSecret    bool   `json:"isSecret,omitempty" jsonschema:"Store the value in the OS keychain"`
	Description string `json:"description,omitempty" jsonschema:"Optional note"`
}

func kvFromInput(items []kvInput) []domain.KeyValue {
	out := make([]domain.KeyValue, len(items))

	for i, it := range items {
		out[i] = kvItem(it)
		if out[i].ID == "" {
			out[i].ID = domain.NewID("kv-")
		}
	}

	return out
}

func kvItem(it kvInput) domain.KeyValue {
	enabled := true
	if it.Enabled != nil {
		enabled = *it.Enabled
	}

	return domain.KeyValue{
		ID:          it.ID,
		Key:         it.Key,
		Value:       it.Value,
		Enabled:     enabled,
		IsSecret:    it.IsSecret,
		Description: it.Description,
	}
}

// applyKVInput turns the list an agent sent into the list to store, replacing prev. An item without
// an ID takes over the ID of the stored item with the same key, and a redacted marker takes the
// stored secret. The ID matters: a secret in the keychain is filed under it.
func applyKVInput(prev []domain.KeyValue, in []kvInput) []domain.KeyValue {
	items := make([]domain.KeyValue, len(in))
	taken := make(map[string]bool, len(in))

	for i, it := range in {
		items[i] = kvItem(it)
		if it.ID != "" {
			taken[it.ID] = true
		}
	}

	for i := range items {
		if items[i].ID != "" {
			continue
		}

		for _, p := range prev {
			if p.ID != "" && p.Key == items[i].Key && !taken[p.ID] {
				items[i].ID = p.ID
				taken[p.ID] = true

				break
			}
		}
	}

	merged := mergePreservingRedacted(prev, items)
	for i := range merged {
		if merged[i].ID == "" {
			merged[i].ID = domain.NewID("kv-")
		}
	}

	return merged
}

// mergeAuthPlaceholders keeps a stored credential wherever the agent sent the redaction marker
// back, which is what it received when it read the request.
func mergeAuthPlaceholders(prev, incoming domain.AuthConfig) domain.AuthConfig {
	if prev.Type != incoming.Type {
		return incoming
	}

	stored := prev.SecretFields()

	for i, field := range incoming.SecretFields() {
		if *field.Value == redact.Placeholder {
			*field.Value = *stored[i].Value
		}
	}

	return incoming
}
