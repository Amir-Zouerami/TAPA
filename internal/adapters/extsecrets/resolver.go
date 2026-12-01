// Package extsecrets resolves variable values that reference an external secret manager
// (HashiCorp Vault, 1Password CLI, AWS Secrets Manager) so secrets never need to be stored in TAPA.
package extsecrets

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"golang.org/x/sync/singleflight"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	schemeVault = "vault://"
	schemeOP    = "op://"
	schemeAWS   = "awssm://"

	cacheTTL      = 60 * time.Second
	lookupTimeout = 30 * time.Second
)

// Resolver fetches secrets for references such as:
//
//	vault://secret/myapp/db#password   (KV v1/v2; VAULT_ADDR, VAULT_TOKEN or ~/.vault-token, VAULT_NAMESPACE)
//	op://Vault/Item/field              (1Password CLI `op read`, must be signed in)
//	awssm://prod/db-creds#password     (AWS Secrets Manager via the default credential chain)
//
// Values are cached briefly so a collection run or load test does not hit the provider per request.
type Resolver struct {
	// Overridable seams for tests.
	getenv   func(string) string
	readFile func(string) ([]byte, error)
	runOP    func(ctx context.Context, ref string) (string, error)
	awsFetch func(ctx context.Context, secretID string) (string, error)

	mu     sync.Mutex
	cache  map[string]cacheEntry
	flight singleflight.Group
}

type cacheEntry struct {
	value   string
	expires time.Time
}

// NewResolver creates a Resolver using the process environment and real providers.
func NewResolver() *Resolver {
	return &Resolver{
		getenv:   os.Getenv,
		readFile: os.ReadFile,
		runOP:    runOnePasswordRead,
		awsFetch: fetchAWSSecret,
		cache:    make(map[string]cacheEntry),
	}
}

// IsReference reports whether value is an external secret reference.
func IsReference(value string) bool {
	return domain.IsExternalSecretRef(value)
}

// Resolve returns the secret for ref, or ref unchanged when it is not a reference.
func (r *Resolver) Resolve(ctx context.Context, original string) (string, error) {
	if !IsReference(original) {
		return original, nil
	}

	ref := strings.TrimSpace(original)

	// Provider settings are part of the key so switching VAULT_ADDR/VAULT_NAMESPACE never serves a stale value.
	key := ref + "\x00" + r.getenv("VAULT_ADDR") + "\x00" + r.getenv("VAULT_NAMESPACE")

	r.mu.Lock()
	if e, ok := r.cache[key]; ok && time.Now().Before(e.expires) {
		r.mu.Unlock()
		return e.value, nil
	}

	r.mu.Unlock()

	// Collapse concurrent misses (e.g. load-test virtual users) into one provider call. The shared
	// lookup must not die with the first caller's context, so it gets its own bounded one.
	v, err, _ := r.flight.Do(key, func() (any, error) {
		lookupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), lookupTimeout)
		defer cancel()

		val, err := r.lookup(lookupCtx, ref)
		if err != nil {
			return "", err
		}

		r.store(key, val)

		return val, nil
	})
	if err != nil {
		return "", err
	}

	return v.(string), nil
}

func (r *Resolver) lookup(ctx context.Context, ref string) (string, error) {
	switch {
	case strings.HasPrefix(ref, schemeVault):
		return r.resolveVault(ctx, strings.TrimPrefix(ref, schemeVault))
	case strings.HasPrefix(ref, schemeOP):
		return r.runOP(ctx, ref)
	default:
		return r.resolveAWS(ctx, strings.TrimPrefix(ref, schemeAWS))
	}
}

// store caches a value and drops entries that have already expired, so the cache cannot grow without bound.
func (r *Resolver) store(key, val string) {
	now := time.Now()

	r.mu.Lock()
	defer r.mu.Unlock()

	for k, e := range r.cache {
		if now.After(e.expires) {
			delete(r.cache, k)
		}
	}

	r.cache[key] = cacheEntry{value: val, expires: now.Add(cacheTTL)}
}

// ClearCache drops cached secrets (e.g. after the user rotates a credential).
func (r *Resolver) ClearCache() {
	r.mu.Lock()
	r.cache = make(map[string]cacheEntry)
	r.mu.Unlock()
}

func splitField(spec string) (path, field string) {
	path, field, _ = strings.Cut(spec, "#")
	return path, field
}

func (r *Resolver) vaultToken() (string, error) {
	if t := strings.TrimSpace(r.getenv("VAULT_TOKEN")); t != "" {
		return t, nil
	}

	home, err := os.UserHomeDir()
	if err == nil {
		if raw, readErr := r.readFile(filepath.Join(home, ".vault-token")); readErr == nil {
			if t := strings.TrimSpace(string(raw)); t != "" {
				return t, nil
			}
		}
	}

	return "", fmt.Errorf("vault: no token (set VAULT_TOKEN or run `vault login`)")
}

func (r *Resolver) resolveVault(ctx context.Context, spec string) (string, error) {
	addr := strings.TrimRight(strings.TrimSpace(r.getenv("VAULT_ADDR")), "/")
	if addr == "" {
		return "", fmt.Errorf("vault: VAULT_ADDR is not set")
	}

	if err := requireSecureVaultAddr(addr); err != nil {
		return "", err
	}

	token, err := r.vaultToken()
	if err != nil {
		return "", err
	}

	path, field := splitField(spec)
	mount, rest, ok := strings.Cut(strings.Trim(path, "/"), "/")
	if !ok || mount == "" || rest == "" {
		return "", fmt.Errorf("vault: reference must look like vault://<mount>/<path>#<field>")
	}

	if field == "" {
		field = "value"
	}

	// KV v2 first (/mount/data/path); fall back to KV v1 (/mount/path) on 404.
	for _, endpoint := range []string{
		fmt.Sprintf("%s/v1/%s/data/%s", addr, escapePath(mount), escapePath(rest)),
		fmt.Sprintf("%s/v1/%s/%s", addr, escapePath(mount), escapePath(rest)),
	} {
		val, status, getErr := r.vaultGet(ctx, endpoint, token, field)
		if getErr != nil {
			return "", getErr
		}

		if status == http.StatusNotFound {
			continue
		}

		return val, nil
	}

	return "", fmt.Errorf("vault: secret %q not found", path)
}

func escapePath(p string) string {
	segs := strings.Split(p, "/")
	for i, s := range segs {
		segs[i] = url.PathEscape(s)
	}

	return strings.Join(segs, "/")
}

func (r *Resolver) vaultGet(ctx context.Context, endpoint, token, field string) (string, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", 0, err
	}

	req.Header.Set("X-Vault-Token", token)
	if ns := strings.TrimSpace(r.getenv("VAULT_NAMESPACE")); ns != "" {
		req.Header.Set("X-Vault-Namespace", ns)
	}

	client, err := r.vaultClient()
	if err != nil {
		return "", 0, err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", 0, fmt.Errorf("vault request: %w", err)
	}

	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "", resp.StatusCode, nil
	}

	if resp.StatusCode >= 400 {
		return "", resp.StatusCode, fmt.Errorf("vault returned HTTP %d", resp.StatusCode)
	}

	var payload struct {
		Data map[string]any `json:"data"`
	}

	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return "", resp.StatusCode, fmt.Errorf("vault response: %w", err)
	}

	data := payload.Data
	// KV v2 nests the secret under data.data.
	if inner, ok := data["data"].(map[string]any); ok {
		if _, hasMeta := data["metadata"]; hasMeta {
			data = inner
		}
	}

	raw, ok := data[field]
	if !ok {
		return "", resp.StatusCode, fmt.Errorf("vault: field %q not found in secret", field)
	}

	return stringify(raw), resp.StatusCode, nil
}

func stringify(v any) string {
	if s, ok := v.(string); ok {
		return s
	}

	b, _ := json.Marshal(v)
	return string(b)
}

func (r *Resolver) resolveAWS(ctx context.Context, spec string) (string, error) {
	id, field := splitField(spec)
	if strings.TrimSpace(id) == "" {
		return "", fmt.Errorf("awssm: reference must look like awssm://<secret-id>#<json-key>")
	}

	secret, err := r.awsFetch(ctx, id)
	if err != nil {
		return "", err
	}

	if field == "" {
		return secret, nil
	}

	var obj map[string]any
	if err := json.Unmarshal([]byte(secret), &obj); err != nil {
		return "", fmt.Errorf("awssm: secret %q is not a JSON object, cannot select %q", id, field)
	}

	v, ok := obj[field]
	if !ok {
		return "", fmt.Errorf("awssm: key %q not found in secret %q", field, id)
	}

	return stringify(v), nil
}

func fetchAWSSecret(ctx context.Context, secretID string) (string, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return "", fmt.Errorf("awssm: load AWS config: %w", err)
	}

	out, err := secretsmanager.NewFromConfig(cfg).GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: &secretID,
	})
	if err != nil {
		return "", fmt.Errorf("awssm: get secret %q: %w", secretID, err)
	}

	if out.SecretString != nil {
		return *out.SecretString, nil
	}

	return string(out.SecretBinary), nil
}

func runOnePasswordRead(ctx context.Context, ref string) (string, error) {
	if _, err := exec.LookPath("op"); err != nil {
		return "", fmt.Errorf("1password: `op` CLI not found in PATH")
	}

	cctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// ref always starts with "op://", so it cannot be parsed as a CLI flag.
	out, err := exec.CommandContext(cctx, "op", "read", "--no-newline", ref).Output()
	if err != nil {
		var stderr string
		if ee, ok := err.(*exec.ExitError); ok {
			stderr = strings.TrimSpace(string(ee.Stderr))
		}

		return "", fmt.Errorf("1password: op read failed: %s", firstNonEmpty(stderr, err.Error()))
	}

	return string(out), nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}

	return ""
}

// vaultClient builds the HTTP client for one Vault call. It never follows redirects (the token header
// must not be forwarded to another host) and honours VAULT_CACERT / VAULT_SKIP_VERIFY for private CAs.
func (r *Resolver) vaultClient() (*http.Client, error) {
	tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}

	if skip, _ := strconv.ParseBool(r.getenv("VAULT_SKIP_VERIFY")); skip {
		tlsCfg.InsecureSkipVerify = true // #nosec G402 -- explicit opt-in via the standard Vault env var
	}

	if caPath := strings.TrimSpace(r.getenv("VAULT_CACERT")); caPath != "" {
		pem, err := r.readFile(caPath)
		if err != nil {
			return nil, fmt.Errorf("vault: read VAULT_CACERT: %w", err)
		}

		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("vault: VAULT_CACERT %q has no valid PEM certificates", caPath)
		}

		tlsCfg.RootCAs = pool
	}

	return &http.Client{
		Timeout:       10 * time.Second,
		Transport:     &http.Transport{TLSClientConfig: tlsCfg},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}, nil
}

// requireSecureVaultAddr refuses to send a Vault token over cleartext HTTP unless the server is local.
func requireSecureVaultAddr(addr string) error {
	u, err := url.Parse(addr)
	if err != nil || u.Host == "" {
		return fmt.Errorf("vault: VAULT_ADDR %q is not a valid URL", addr)
	}

	if strings.EqualFold(u.Scheme, "https") {
		return nil
	}

	host := u.Hostname()
	if ip := net.ParseIP(host); strings.EqualFold(u.Scheme, "http") && (strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())) {
		return nil
	}

	return fmt.Errorf("vault: refusing to send a token over cleartext to %q (use https://)", u.Host)
}
