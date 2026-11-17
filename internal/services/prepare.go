package services

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

var templateNameRe = regexp.MustCompile(`\{\{\s*([^}]+?)\s*\}\}`)

// prepareOptions tells prepare which lazily resolved variables the caller will actually use.
type prepareOptions struct {
	// resolveAll resolves every external secret reference, failing on the first unreachable one.
	resolveAll bool
	// local holds per-run variables (a data row of a collection run); they outrank every other scope.
	local map[string]string
	// texts are extra templates the caller expands itself (OAuth2 endpoints, hover previews).
	texts []string
}

// preparedExecution is a request ready to run: inheritance applied, secrets hydrated and variable
// scopes built. The scopes are read-only once prepare returns; concurrent load-test workers share them.
type preparedExecution struct {
	req       domain.Request
	scopes    domain.VariableScope
	activeEnv *domain.Environment
	// secrets lists the plaintext secret values involved, so they can be masked in persisted output.
	secrets []string
}

// pendingVar is a variable whose value could not be filled in eagerly: either it points at an
// external secret provider, or its keychain entry is missing. It only matters if the request uses it.
type pendingVar struct {
	target  map[string]string
	scope   string
	key     string
	raw     string
	missing error
}

// prepareExecution is prepare with default options, in the shape most callers need.
func (s *core) prepareExecution(ctx context.Context, req domain.Request, activeEnvID string) (domain.Request, domain.VariableScope, *domain.Environment, error) {
	p, err := s.prepare(ctx, req, activeEnvID, prepareOptions{})

	return p.req, p.scopes, p.activeEnv, err
}

// prepare builds variable scopes, applies setting defaults and folder/collection inheritance,
// hydrates keychain secrets, and resolves the external secret references the request depends on.
func (s *core) prepare(ctx context.Context, req domain.Request, activeEnvID string, opts prepareOptions) (preparedExecution, error) {
	p := preparedExecution{req: req, scopes: newScopes()}

	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return p, err
	}

	pending := s.loadEnvironmentScopes(ctx, envs, activeEnvID, &p)

	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return p, err
	}

	parentCol, hasCol := findByID(cols, p.req.CollectionID, func(c *domain.Collection) string { return c.ID })
	if hasCol {
		pending = append(pending, s.loadCollectionScope(ctx, parentCol, &p)...)
	}

	s.applySettingsDefaults(ctx, &p.req)

	chain, err := s.folderChain(ctx, p.req)
	if err != nil {
		return p, err
	}

	var colPtr *domain.Collection
	if hasCol {
		colPtr = &parentCol
	}

	if err := s.applyInheritance(ctx, &p, colPtr, chain); err != nil {
		return p, err
	}

	if err := s.resolvePending(ctx, pending, &p, opts); err != nil {
		return p, err
	}

	for k, v := range opts.local {
		p.scopes.Local[k] = v
	}

	return p, nil
}

func newScopes() domain.VariableScope {
	return domain.VariableScope{
		Global:      make(map[string]string),
		Collection:  make(map[string]string),
		Environment: make(map[string]string),
		Local:       make(map[string]string),
		Secret:      make(map[string]bool),
	}
}

// loadEnvironmentScopes fills the global and active-environment scopes. Global environments are
// applied in a stable order (name, then id) so overlapping keys resolve deterministically.
func (s *core) loadEnvironmentScopes(ctx context.Context, envs []domain.Environment, activeEnvID string, p *preparedExecution) []pendingVar {
	ordered := make([]domain.Environment, len(envs))
	copy(ordered, envs)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Name != ordered[j].Name {
			return ordered[i].Name < ordered[j].Name
		}

		return ordered[i].ID < ordered[j].ID
	})

	var pending []pendingVar

	for i := range ordered {
		env := &ordered[i]

		target, scope := p.scopes.Environment, domain.ScopeEnvironment
		switch {
		case env.IsGlobal:
			target, scope = p.scopes.Global, domain.ScopeGlobal
		case env.ID != activeEnvID:
			continue
		default:
			p.activeEnv = env
		}

		for _, v := range env.Variables {
			pv := s.loadVariable(ctx, p, target, scope, v, envSecretKey(env.ID, v.Key))
			if pv != nil {
				pending = append(pending, *pv)
			}
		}
	}

	return pending
}

func (s *core) loadCollectionScope(ctx context.Context, col domain.Collection, p *preparedExecution) []pendingVar {
	var pending []pendingVar

	for _, v := range col.Variables {
		key := kvSecretKey(secretEntityCollection, col.ID, listVariables, v.ID)
		if pv := s.loadVariable(ctx, p, p.scopes.Collection, domain.ScopeCollection, v, key); pv != nil {
			pending = append(pending, *pv)
		}
	}

	return pending
}

// loadVariable stores one variable into target, or returns it as pending when it needs a keychain
// entry that is missing or an external secret reference that is resolved on demand.
func (s *core) loadVariable(ctx context.Context, p *preparedExecution, target map[string]string, scope string, v domain.KeyValue, keychainKey string) *pendingVar {
	if !v.Enabled || v.Key == "" {
		return nil
	}

	val := v.Value
	if v.IsSecret {
		p.scopes.Secret[scope+":"+v.Key] = true
	}

	if v.IsSecret && val == domain.KeychainPlaceholder {
		sec, err := s.vlt(ctx).fetch(ctx, fmt.Sprintf("variable %q", v.Key), keychainKey)
		if err != nil {
			return &pendingVar{target: target, scope: scope, key: v.Key, missing: err}
		}

		val = sec
	}

	if domain.IsExternalSecretRef(val) {
		p.scopes.Secret[scope+":"+v.Key] = true
		return &pendingVar{target: target, scope: scope, key: v.Key, raw: val}
	}

	if v.IsSecret && val != "" {
		p.secrets = append(p.secrets, val)
	}

	target[v.Key] = val

	return nil
}

// applySettingsDefaults fills transport options the request left unset from the user's settings.
func (s *core) applySettingsDefaults(ctx context.Context, req *domain.Request) {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		return
	}

	if req.TimeoutMs <= 0 {
		req.TimeoutMs = cfg.DefaultTimeoutMs
	}

	if req.ProxyURL == "" {
		switch cfg.EffectiveProxyMode() {
		case domain.ProxyNone:
			req.ProxyOff = true
		case domain.ProxyCustom:
			if strings.TrimSpace(cfg.ProxyURL) != "" {
				req.ProxyURL = cfg.ProxyURL
				req.ProxyBypass = cfg.ProxyBypass
			}
		}
	}

	if req.FollowRedirects && req.MaxRedirects <= 0 {
		req.MaxRedirects = cfg.MaxRedirects
	}
}

// folderChain returns the ancestor folders of the request, nearest first. The walk stops at cycles
// and at folders that belong to another collection.
func (s *core) folderChain(ctx context.Context, req domain.Request) ([]domain.Folder, error) {
	if req.FolderID == "" {
		return nil, nil
	}

	all, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return nil, err
	}

	byID := make(map[string]domain.Folder, len(all))
	for _, f := range all {
		byID[f.ID] = f
	}

	var chain []domain.Folder

	visited := make(map[string]bool)

	for cur := req.FolderID; cur != "" && !visited[cur]; {
		visited[cur] = true

		f, ok := byID[cur]
		if !ok || (req.CollectionID != "" && f.CollectionID != req.CollectionID) {
			break
		}

		chain = append(chain, f)
		cur = f.ParentID
	}

	return chain, nil
}

func inheritsAuth(a domain.AuthConfig) bool {
	return a.Type == domain.AuthInherit || a.Type == ""
}

// applyInheritance hydrates the request's own keychain secrets, then resolves inherited auth
// (nearest folder, then root folder, then collection) and merges shared headers
// (collection, root folder, nearest folder, request).
func (s *core) applyInheritance(ctx context.Context, p *preparedExecution, col *domain.Collection, chain []domain.Folder) error {
	req := &p.req

	own, err := s.vlt(ctx).open(ctx, requestSlots(req, false))
	if err != nil {
		return err
	}

	p.secrets = append(p.secrets, own...)

	if inheritsAuth(req.Auth) {
		if err := s.inheritAuth(ctx, p, col, chain); err != nil {
			return err
		}
	}

	inherited, err := s.collectSharedHeaders(ctx, p, col, chain)
	if err != nil {
		return err
	}

	if len(inherited) > 0 {
		req.Headers = mergeHeaders(inherited, req.Headers)
	}

	return nil
}

func (s *core) inheritAuth(ctx context.Context, p *preparedExecution, col *domain.Collection, chain []domain.Folder) error {
	for _, f := range chain {
		if f.SharedAuth.Type == "" || f.SharedAuth.Type == domain.AuthInherit {
			continue
		}

		auth := f.SharedAuth

		secrets, err := s.vlt(ctx).open(ctx, authSlots(secretEntityFolder, f.ID, &auth))
		if err != nil {
			return err
		}

		p.secrets = append(p.secrets, secrets...)
		p.req.Auth = auth

		return nil
	}

	if col != nil && col.SharedAuth.Type != "" {
		auth := col.SharedAuth

		secrets, err := s.vlt(ctx).open(ctx, authSlots(secretEntityCollection, col.ID, &auth))
		if err != nil {
			return err
		}

		p.secrets = append(p.secrets, secrets...)
		p.req.Auth = auth
	}

	return nil
}

func (s *core) collectSharedHeaders(ctx context.Context, p *preparedExecution, col *domain.Collection, chain []domain.Folder) ([]domain.KeyValue, error) {
	var inherited []domain.KeyValue

	if col != nil {
		headers := cloneKVs(col.SharedHeaders)

		secrets, err := s.vlt(ctx).open(ctx, kvSlots(secretEntityCollection, col.ID, listSharedHeaders, headers, false))
		if err != nil {
			return nil, err
		}

		p.secrets = append(p.secrets, secrets...)
		inherited = append(inherited, headers...)
	}

	for i := len(chain) - 1; i >= 0; i-- {
		headers := cloneKVs(chain[i].SharedHeaders)

		secrets, err := s.vlt(ctx).open(ctx, kvSlots(secretEntityFolder, chain[i].ID, listSharedHeaders, headers, false))
		if err != nil {
			return nil, err
		}

		p.secrets = append(p.secrets, secrets...)
		inherited = append(inherited, headers...)
	}

	return inherited, nil
}

// resolvePending fills in the variables that need a keychain or external-provider lookup, but only
// the ones the request (or the caller's extra texts) can reach, so an unreachable Vault entry used
// elsewhere never blocks unrelated requests.
func (s *core) resolvePending(ctx context.Context, pending []pendingVar, p *preparedExecution, opts prepareOptions) error {
	if len(pending) == 0 {
		return nil
	}

	needed, all := neededVariableNames(p.req, opts)

	var refs []pendingVar

	for _, pv := range pending {
		if !all && !needed[pv.key] {
			continue
		}

		if pv.missing != nil {
			return pv.missing
		}

		refs = append(refs, pv)
	}

	// Plain values are already in place, so references that mention other variables can expand now.
	for _, pv := range refs {
		ref, _ := domain.ResolveTemplate(pv.raw, p.scopes)

		val, err := s.resolveExternalSecret(ctx, pv.key, ref)
		if err != nil {
			return err
		}

		pv.target[pv.key] = val
		if val != "" {
			p.secrets = append(p.secrets, val)
		}
	}

	return nil
}

// neededVariableNames collects every {{name}} the request or the caller's texts mention. Scripts
// can build variable names dynamically, so a request that has any resolves everything.
func neededVariableNames(req domain.Request, opts prepareOptions) (map[string]bool, bool) {
	if opts.resolveAll || req.PreRequestScript != "" || req.TestScript != "" {
		return nil, true
	}

	blob, err := json.Marshal(req)
	if err != nil {
		return nil, true
	}

	needed := make(map[string]bool)

	for _, text := range append([]string{string(blob)}, opts.texts...) {
		for _, m := range templateNameRe.FindAllStringSubmatch(text, -1) {
			needed[strings.TrimSpace(m[1])] = true
		}
	}

	return needed, false
}

// resolveExternalSecret expands a vault://, op:// or awssm:// reference. Failures abort the request
// so a missing secret is never silently sent as the literal reference.
func (s *core) resolveExternalSecret(ctx context.Context, name, ref string) (string, error) {
	resolved, err := s.extSecrets.Resolve(ctx, ref)
	if err != nil {
		return "", fmt.Errorf("resolve secret reference for variable %q: %w", name, err)
	}

	return resolved, nil
}

// mergeHeaders applies override on top of base; an enabled override replaces a base header of the same name.
func mergeHeaders(base, override []domain.KeyValue) []domain.KeyValue {
	seen := make(map[string]bool, len(override))

	for _, h := range override {
		if h.Enabled && h.Key != "" {
			seen[strings.ToLower(h.Key)] = true
		}
	}

	var merged []domain.KeyValue

	for _, h := range base {
		if h.Enabled && h.Key != "" && !seen[strings.ToLower(h.Key)] {
			merged = append(merged, h)
		}
	}

	return append(merged, override...)
}

// findByID returns a copy of the first item whose id matches.
func findByID[T any](items []T, id string, idOf func(*T) string) (T, bool) {
	for i := range items {
		if idOf(&items[i]) == id {
			return items[i], true
		}
	}

	var zero T

	return zero, false
}
