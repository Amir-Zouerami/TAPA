package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// Entity types used to scope keychain entries.
const (
	secretEntityCollection = "collection"
	secretEntityFolder     = "folder"
	secretEntityRequest    = "request"
)

// Names of the key/value lists that can carry secret entries.
const (
	listHeaders       = "headers"
	listQueryParams   = "queryParams"
	listPathParams    = "pathParams"
	listCookies       = "cookies"
	listVariables     = "variables"
	listSharedHeaders = "sharedHeaders"
)

// pureTemplateRe matches a value that is nothing but one {{variable}} reference; such a value holds
// no credential of its own and stays readable in the database.
var pureTemplateRe = regexp.MustCompile(`^\s*\{\{[^{}]+\}\}\s*$`)

// secretVault owns the placeholder protocol for secrets at rest: secret-bearing fields live in the
// OS keychain, the database only stores domain.KeychainPlaceholder. Every write is fail-closed, so a
// failed keychain write never results in a plaintext secret being persisted.
type secretVault struct {
	store ports.SecretStore
}

// secretSlot is one writable string that may hold a secret, together with the keychain entry that
// backs it.
type secretSlot struct {
	label    string
	key      string
	value    *string
	isSecret bool
	enabled  bool
}

func newSecretVault(store ports.SecretStore) *secretVault {
	return &secretVault{store: store}
}

func (v *secretVault) available() bool {
	return v != nil && v.store != nil
}

// escapeKeyPart keeps entity IDs and names from colliding when joined with ':' separators.
func escapeKeyPart(part string) string {
	return url.QueryEscape(part)
}

// envSecretKey is the keychain entry of an environment variable. The format predates the vault and
// is kept so existing workspaces keep working.
func envSecretKey(envID, key string) string {
	return fmt.Sprintf("env:%s:%s", envID, key)
}

func kvSecretKey(entityType, entityID, list, kvID string) string {
	return strings.Join([]string{"kv", entityType, escapeKeyPart(entityID), list, escapeKeyPart(kvID)}, ":")
}

func authSecretKey(entityType, entityID, field string) string {
	return strings.Join([]string{"auth", entityType, escapeKeyPart(entityID), field}, ":")
}

func cloneKVs(items []domain.KeyValue) []domain.KeyValue {
	if items == nil {
		return nil
	}

	out := make([]domain.KeyValue, len(items))
	copy(out, items)

	return out
}

// kvSlots exposes the entries of one key/value list. The slice must already be private to the caller.
// With assignIDs, entries without a unique ID get one, because the keychain entry is keyed by it.
func kvSlots(entityType, entityID, list string, items []domain.KeyValue, assignIDs bool) []secretSlot {
	slots := make([]secretSlot, 0, len(items))
	seen := make(map[string]bool, len(items))

	for i := range items {
		item := &items[i]
		if assignIDs && (item.ID == "" || seen[item.ID]) {
			item.ID = domain.NewID("kv-")
		}

		seen[item.ID] = true

		slots = append(slots, secretSlot{
			label:    fmt.Sprintf("%s %q", list, item.Key),
			key:      kvSecretKey(entityType, entityID, list, item.ID),
			value:    &item.Value,
			isSecret: item.IsSecret,
			enabled:  item.Enabled,
		})
	}

	return slots
}

func authSlots(entityType, entityID string, auth *domain.AuthConfig) []secretSlot {
	fields := auth.SecretFields()
	slots := make([]secretSlot, 0, len(fields))

	for _, field := range fields {
		slots = append(slots, secretSlot{
			label:    "auth " + field.Name,
			key:      authSecretKey(entityType, entityID, field.Name),
			value:    field.Value,
			isSecret: !pureTemplateRe.MatchString(*field.Value),
			enabled:  true,
		})
	}

	return slots
}

// collectionSlots clones the secret-bearing lists of col, so the caller's slices are never mutated.
func collectionSlots(col *domain.Collection, assignIDs bool) []secretSlot {
	col.Variables = cloneKVs(col.Variables)
	col.SharedHeaders = cloneKVs(col.SharedHeaders)

	slots := kvSlots(secretEntityCollection, col.ID, listVariables, col.Variables, assignIDs)
	slots = append(slots, kvSlots(secretEntityCollection, col.ID, listSharedHeaders, col.SharedHeaders, assignIDs)...)

	return append(slots, authSlots(secretEntityCollection, col.ID, &col.SharedAuth)...)
}

func folderSlots(f *domain.Folder, assignIDs bool) []secretSlot {
	f.SharedHeaders = cloneKVs(f.SharedHeaders)

	slots := kvSlots(secretEntityFolder, f.ID, listSharedHeaders, f.SharedHeaders, assignIDs)

	return append(slots, authSlots(secretEntityFolder, f.ID, &f.SharedAuth)...)
}

func requestSlots(req *domain.Request, assignIDs bool) []secretSlot {
	req.Headers = cloneKVs(req.Headers)
	req.QueryParams = cloneKVs(req.QueryParams)
	req.PathParams = cloneKVs(req.PathParams)
	req.Cookies = cloneKVs(req.Cookies)

	slots := kvSlots(secretEntityRequest, req.ID, listHeaders, req.Headers, assignIDs)
	slots = append(slots, kvSlots(secretEntityRequest, req.ID, listQueryParams, req.QueryParams, assignIDs)...)
	slots = append(slots, kvSlots(secretEntityRequest, req.ID, listPathParams, req.PathParams, assignIDs)...)
	slots = append(slots, kvSlots(secretEntityRequest, req.ID, listCookies, req.Cookies, assignIDs)...)

	return append(slots, authSlots(secretEntityRequest, req.ID, &req.Auth)...)
}

// secretTx batches keychain mutations around one database write. New values are written up front
// (with an undo trail), obsolete entries are only deleted after the database commit succeeded.
type secretTx struct {
	vault   *secretVault
	undo    []func(context.Context)
	deletes map[string]struct{}
}

func (v *secretVault) begin() *secretTx {
	return &secretTx{vault: v, deletes: make(map[string]struct{})}
}

// put stores value under key, remembering the previous value so rollback can restore it.
func (t *secretTx) put(ctx context.Context, key, value string) error {
	if !t.vault.available() {
		return errors.New("secret store is not configured")
	}

	previous, getErr := t.vault.store.GetSecret(ctx, key)
	hadPrevious := getErr == nil

	if err := t.vault.store.SetSecret(ctx, key, value); err != nil {
		return err
	}

	t.undo = append(t.undo, func(undoCtx context.Context) {
		if hadPrevious {
			_ = t.vault.store.SetSecret(undoCtx, key, previous)
			return
		}

		_ = t.vault.store.DeleteSecret(undoCtx, key)
	})

	return nil
}

func (t *secretTx) scheduleDelete(key string) {
	t.deletes[key] = struct{}{}
}

// rollback undoes the writes of this transaction and drops the scheduled deletions.
func (t *secretTx) rollback(ctx context.Context) {
	for i := len(t.undo) - 1; i >= 0; i-- {
		t.undo[i](ctx)
	}

	t.undo = nil
	t.deletes = nil
}

// commit removes the entries that are no longer referenced. Failures are logged, not fatal: the
// database already no longer points at them.
func (t *secretTx) commit(ctx context.Context) {
	if !t.vault.available() {
		return
	}

	for key := range t.deletes {
		if err := t.vault.store.DeleteSecret(ctx, key); err != nil {
			slog.Warn("could not delete obsolete keychain entry", "key", key, "error", err)
		}
	}

	t.undo = nil
	t.deletes = nil
}

// seal moves the secrets in next into the keychain and replaces them with the placeholder. Entries of
// prev that next no longer references are scheduled for deletion.
func (t *secretTx) seal(ctx context.Context, next, prev []secretSlot) error {
	used := make(map[string]bool, len(next))

	for _, slot := range next {
		if err := t.sealSlot(ctx, slot, used); err != nil {
			return err
		}
	}

	t.releaseUnused(prev, used)

	return nil
}

func (t *secretTx) sealSlot(ctx context.Context, slot secretSlot, used map[string]bool) error {
	val := *slot.value

	if !slot.isSecret {
		// A secret that was un-marked in the UI becomes a normal value again.
		if val == domain.KeychainPlaceholder {
			*slot.value = t.vault.recall(ctx, slot.key)
		}

		return nil
	}

	switch val {
	case "":
		return nil
	case domain.KeychainPlaceholder:
		used[slot.key] = true
	case domain.RedactedPlaceholder:
		// A redacted bundle must not wipe a real local secret, and must not leave the marker behind.
		if t.vault.has(ctx, slot.key) {
			*slot.value = domain.KeychainPlaceholder
			used[slot.key] = true
		} else {
			*slot.value = ""
		}
	default:
		if err := t.put(ctx, slot.key, val); err != nil {
			return fmt.Errorf("store secret (%s) in keychain: %w", slot.label, err)
		}

		*slot.value = domain.KeychainPlaceholder
		used[slot.key] = true
	}

	return nil
}

// releaseUnused schedules deletion of every keychain-backed slot in prev that is not in used.
func (t *secretTx) releaseUnused(prev []secretSlot, used map[string]bool) {
	for _, slot := range prev {
		if *slot.value == domain.KeychainPlaceholder && !used[slot.key] {
			t.scheduleDelete(slot.key)
		}
	}
}

// releaseAll schedules deletion of every keychain-backed slot (used when an entity is deleted).
func (t *secretTx) releaseAll(slots []secretSlot) {
	t.releaseUnused(slots, nil)
}

func (v *secretVault) has(ctx context.Context, key string) bool {
	if !v.available() {
		return false
	}

	_, err := v.store.GetSecret(ctx, key)

	return err == nil
}

// recall returns the stored secret or "" when it is unavailable.
func (v *secretVault) recall(ctx context.Context, key string) string {
	if !v.available() {
		return ""
	}

	sec, err := v.store.GetSecret(ctx, key)
	if err != nil {
		return ""
	}

	return sec
}

// open replaces placeholders in slots with the real secret values and returns every plaintext
// secret it saw (for redaction). A missing entry on an enabled slot is an error, so a request is
// never sent with the placeholder as its credential.
func (v *secretVault) open(ctx context.Context, slots []secretSlot) ([]string, error) {
	var secrets []string

	for _, slot := range slots {
		if *slot.value == domain.KeychainPlaceholder {
			if !slot.enabled {
				*slot.value = ""
				continue
			}

			sec, err := v.fetch(ctx, slot.label, slot.key)
			if err != nil {
				return nil, err
			}

			*slot.value = sec
		}

		if slot.isSecret && *slot.value != "" {
			secrets = append(secrets, *slot.value)
		}
	}

	return secrets, nil
}

// fetch reads one keychain entry, naming what it was for in the error.
func (v *secretVault) fetch(ctx context.Context, label, key string) (string, error) {
	if !v.available() {
		return "", fmt.Errorf("secret for %s is stored in the keychain, but no secret store is configured", label)
	}

	sec, err := v.store.GetSecret(ctx, key)
	if err != nil {
		if errors.Is(err, ports.ErrSecretNotFound) {
			return "", fmt.Errorf("secret for %s is missing from the keychain; re-enter it", label)
		}

		return "", fmt.Errorf("read secret for %s from the keychain: %w", label, err)
	}

	return sec, nil
}

// sealCollection externalizes the secrets of next; prev is the currently stored version (or nil).
func (t *secretTx) sealCollection(ctx context.Context, prev *domain.Collection, next *domain.Collection) error {
	var prevSlots []secretSlot
	if prev != nil {
		prevCopy := *prev
		prevSlots = collectionSlots(&prevCopy, false)
	}

	return t.seal(ctx, collectionSlots(next, true), prevSlots)
}

func (t *secretTx) sealFolder(ctx context.Context, prev *domain.Folder, next *domain.Folder) error {
	var prevSlots []secretSlot
	if prev != nil {
		prevCopy := *prev
		prevSlots = folderSlots(&prevCopy, false)
	}

	return t.seal(ctx, folderSlots(next, true), prevSlots)
}

func (t *secretTx) sealRequest(ctx context.Context, prev *domain.Request, next *domain.Request) error {
	var prevSlots []secretSlot
	if prev != nil {
		prevCopy := *prev
		prevSlots = requestSlots(&prevCopy, false)
	}

	return t.seal(ctx, requestSlots(next, true), prevSlots)
}

// sealEnvironment externalizes secret variables. Environment entries are keyed by variable name
// (the format predates the vault), so renames move the stored value to the new key.
func (t *secretTx) sealEnvironment(ctx context.Context, prev *domain.Environment, env *domain.Environment) error {
	env.Variables = cloneKVs(env.Variables)

	prevKeyByVarID := make(map[string]string)
	if prev != nil {
		for _, pv := range prev.Variables {
			if pv.ID != "" && pv.IsSecret && pv.Key != "" {
				prevKeyByVarID[pv.ID] = pv.Key
			}
		}
	}

	used := make(map[string]bool)

	for i := range env.Variables {
		item := &env.Variables[i]

		if !item.IsSecret {
			if item.Value == domain.KeychainPlaceholder && item.Key != "" {
				item.Value = t.vault.recall(ctx, envSecretKey(env.ID, item.Key))
			}

			continue
		}

		if err := t.sealEnvSecret(ctx, env.ID, item, prevKeyByVarID[item.ID], used); err != nil {
			return err
		}
	}

	if prev != nil {
		for _, pv := range prev.Variables {
			if pv.IsSecret && pv.Key != "" && !used[envSecretKey(env.ID, pv.Key)] {
				t.scheduleDelete(envSecretKey(env.ID, pv.Key))
			}
		}
	}

	return nil
}

func (t *secretTx) sealEnvSecret(ctx context.Context, envID string, item *domain.KeyValue, oldKey string, used map[string]bool) error {
	if item.Key == "" {
		if item.Value != "" && item.Value != domain.KeychainPlaceholder && item.Value != domain.RedactedPlaceholder {
			return errors.New("a secret variable needs a name before its value can be stored safely")
		}

		item.Value = ""

		return nil
	}

	keyName := envSecretKey(envID, item.Key)
	if used[keyName] && item.Value != "" {
		return fmt.Errorf("secret variable %q is defined more than once", item.Key)
	}

	switch item.Value {
	case "":
		return nil
	case domain.KeychainPlaceholder:
		// A renamed keychain-backed variable still carries the placeholder; move the stored secret.
		if oldKey != "" && oldKey != item.Key {
			sec, err := t.vault.fetch(ctx, fmt.Sprintf("variable %q", oldKey), envSecretKey(envID, oldKey))
			if err != nil {
				item.Value = ""
				return nil
			}

			if err := t.put(ctx, keyName, sec); err != nil {
				return fmt.Errorf("move secret %q to %q: %w", oldKey, item.Key, err)
			}
		}

		used[keyName] = true
	case domain.RedactedPlaceholder:
		if t.vault.has(ctx, keyName) {
			item.Value = domain.KeychainPlaceholder
			used[keyName] = true
		} else {
			item.Value = ""
		}
	default:
		if err := t.put(ctx, keyName, item.Value); err != nil {
			return fmt.Errorf("store secret %q in keychain: %w", item.Key, err)
		}

		item.Value = domain.KeychainPlaceholder
		used[keyName] = true
	}

	return nil
}

// envSecretSlots lists the keychain-backed variables of env, for cleanup on delete.
func envSecretSlots(env *domain.Environment) []secretSlot {
	items := cloneKVs(env.Variables)
	slots := make([]secretSlot, 0, len(items))

	for i := range items {
		if !items[i].IsSecret || items[i].Key == "" {
			continue
		}

		slots = append(slots, secretSlot{
			label:    fmt.Sprintf("variable %q", items[i].Key),
			key:      envSecretKey(env.ID, items[i].Key),
			value:    &items[i].Value,
			isSecret: true,
			enabled:  items[i].Enabled,
		})
	}

	return slots
}

// withSecretTx runs seal then save as one unit: when either fails the keychain writes are rolled
// back, and obsolete entries are only deleted after the save succeeded.
func withSecretTx[T any](ctx context.Context, v *secretVault, seal func(*secretTx) error, save func() (T, error)) (T, error) {
	var zero T

	tx := v.begin()

	if err := seal(tx); err != nil {
		tx.rollback(ctx)
		return zero, err
	}

	saved, err := save()
	if err != nil {
		tx.rollback(ctx)
		return zero, err
	}

	tx.commit(ctx)

	return saved, nil
}
