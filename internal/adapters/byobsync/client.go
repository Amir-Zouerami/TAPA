package byobsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync/httpguard"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	maxPullBytes     = 20 << 20
	maxErrorBodySize = 2 << 10
)

// SyncBundle is the portable workspace payload; it lives in domain so services can use it.
type SyncBundle = domain.SyncBundle

// Client communicates with any self-hosted HTTP server implementing TAPA's open BYOB sync contract.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a BYOB sync HTTP client.
func NewClient() *Client {
	return &Client{httpClient: httpguard.NewClient(15 * time.Second)}
}

// Push uploads the local workspace bundle to the user's BYOB sync endpoint.
func (c *Client) Push(ctx context.Context, endpointURL string, token string, bundle SyncBundle) error {
	target, err := syncURL(endpointURL, "/sync/push")
	if err != nil {
		return err
	}

	body, err := json.Marshal(bundle)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	setBearer(req, token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return statusError("push", req, resp)
	}

	// Our own pushes raise the replay floor so an older server copy is rejected on the next pull.
	revisions.record(bundle.Revision)

	return nil
}

// Pull downloads the remote workspace bundle from the user's BYOB sync endpoint.
func (c *Client) Pull(ctx context.Context, endpointURL string, token string) (SyncBundle, error) {
	target, err := syncURL(endpointURL, "/sync/pull")
	if err != nil {
		return SyncBundle{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return SyncBundle{}, err
	}

	setBearer(req, token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SyncBundle{}, err
	}

	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return SyncBundle{}, statusError("pull", req, resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxPullBytes+1))
	if err != nil {
		return SyncBundle{}, err
	}

	if len(raw) > maxPullBytes {
		return SyncBundle{}, fmt.Errorf("BYOB pull from %s exceeds the %d MiB limit", req.URL.Host, maxPullBytes>>20)
	}

	var bundle SyncBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return SyncBundle{}, fmt.Errorf("decode BYOB pull response from %s: %w", req.URL.Host, err)
	}

	return bundle, nil
}

func syncURL(endpointURL, suffix string) (string, error) {
	if strings.TrimSpace(endpointURL) == "" {
		return "", errors.New("BYOB sync URL is not configured")
	}

	if _, err := httpguard.RequireSecureURL(endpointURL); err != nil {
		return "", err
	}

	return strings.TrimRight(strings.TrimSpace(endpointURL), "/") + suffix, nil
}

func setBearer(req *http.Request, token string) {
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
}

func statusError(op string, req *http.Request, resp *http.Response) error {
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodySize))
	msg := fmt.Sprintf("BYOB %s to %s returned HTTP %d", op, req.URL.Host, resp.StatusCode)

	if s := httpguard.Snippet(snippet); s != "" {
		msg += ": " + s
	}

	return errors.New(msg)
}

// conflictCandidate is one local/remote pair of the same entity with its display summaries.
type conflictCandidate struct {
	entityType string
	id         string
	name       string
	local      any
	remote     any
	localSum   string
	remoteSum  string
	localTime  time.Time
	remoteTime time.Time
}

// ComputeConflicts compares local workspace entities against a remote BYOB SyncBundle
// and returns field-level divergence summaries for conflict resolution.
func ComputeConflicts(
	localCols []domain.Collection,
	localReqs []domain.Request,
	localEnvs []domain.Environment,
	remote SyncBundle,
) []domain.SyncConflict {
	var candidates []conflictCandidate

	localColByID := indexByID(localCols, func(c domain.Collection) string { return c.ID })
	for _, rc := range remote.Collections {
		lc, ok := localColByID[rc.ID]
		if !ok {
			continue
		}

		lcCmp, rcCmp := lc, rc
		lcCmp.UpdatedAt, rcCmp.UpdatedAt = time.Time{}, time.Time{}

		candidates = append(candidates, conflictCandidate{
			entityType: "collection", id: rc.ID, name: rc.Name,
			local: lcCmp, remote: rcCmp,
			localSum:   fmt.Sprintf("%s (%d vars, %d headers)", lc.Name, len(lc.Variables), len(lc.SharedHeaders)),
			remoteSum:  fmt.Sprintf("%s (%d vars, %d headers)", rc.Name, len(rc.Variables), len(rc.SharedHeaders)),
			localTime:  lc.UpdatedAt,
			remoteTime: rc.UpdatedAt,
		})
	}

	localReqByID := indexByID(localReqs, func(r domain.Request) string { return r.ID })
	for _, rr := range remote.Requests {
		lr, ok := localReqByID[rr.ID]
		if !ok {
			continue
		}

		lrCmp, rrCmp := lr, rr
		lrCmp.UpdatedAt, rrCmp.UpdatedAt = time.Time{}, time.Time{}

		candidates = append(candidates, conflictCandidate{
			entityType: "request", id: rr.ID, name: rr.Name,
			local: lrCmp, remote: rrCmp,
			localSum:   fmt.Sprintf("%s %s (%d headers)", lr.Method, lr.URL, len(lr.Headers)),
			remoteSum:  fmt.Sprintf("%s %s (%d headers)", rr.Method, rr.URL, len(rr.Headers)),
			localTime:  lr.UpdatedAt,
			remoteTime: rr.UpdatedAt,
		})
	}

	localEnvByID := indexByID(localEnvs, func(e domain.Environment) string { return e.ID })
	for _, re := range remote.Environments {
		le, ok := localEnvByID[re.ID]
		if !ok {
			continue
		}

		leCmp, reCmp := le, re
		leCmp.UpdatedAt, reCmp.UpdatedAt = time.Time{}, time.Time{}

		candidates = append(candidates, conflictCandidate{
			entityType: "environment", id: re.ID, name: re.Name,
			local: leCmp, remote: reCmp,
			localSum:   fmt.Sprintf("%s (%d vars)", le.Name, len(le.Variables)),
			remoteSum:  fmt.Sprintf("%s (%d vars)", re.Name, len(re.Variables)),
			localTime:  le.UpdatedAt,
			remoteTime: re.UpdatedAt,
		})
	}

	conflicts := make([]domain.SyncConflict, 0)

	for _, c := range candidates {
		if !canonicalDiffers(c.local, c.remote) {
			continue
		}

		conflicts = append(conflicts, domain.SyncConflict{
			EntityType:    c.entityType,
			EntityID:      c.id,
			Name:          c.name,
			LocalSummary:  c.localSum,
			RemoteSummary: c.remoteSum,
			DiffText:      fmt.Sprintf("Local: %s | Remote: %s", c.localTime.Format(time.RFC3339), c.remoteTime.Format(time.RFC3339)),
		})
	}

	return conflicts
}

func indexByID[T any](items []T, id func(T) string) map[string]T {
	out := make(map[string]T, len(items))
	for _, it := range items {
		out[id(it)] = it
	}

	return out
}

func canonicalDiffers(a, b any) bool {
	ca, errA := canonicalizeJSON(a)
	cb, errB := canonicalizeJSON(b)
	if errA != nil || errB != nil {
		return true
	}

	return ca != cb
}

func canonicalizeJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}

	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return "", err
	}

	norm, err := json.Marshal(stripEmptyJSONFields(generic))
	if err != nil {
		return "", err
	}

	return string(norm), nil
}

func stripEmptyJSONFields(v any) any {
	switch typed := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(typed))

		for k, val := range typed {
			cleanVal := stripEmptyJSONFields(val)
			if cleanVal == nil {
				continue
			}

			if arr, ok := cleanVal.([]any); ok && len(arr) == 0 {
				continue
			}

			out[k] = cleanVal
		}

		return out
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = stripEmptyJSONFields(item)
		}

		return out
	default:
		return v
	}
}

// Encrypt seals the entity lists of bundle with passphrase.
func (c *Client) Encrypt(bundle domain.SyncBundle, passphrase string) (domain.SyncBundle, error) {
	return EncryptBundle(bundle, passphrase)
}

// Decrypt opens an encrypted bundle with passphrase.
func (c *Client) Decrypt(bundle domain.SyncBundle, passphrase string) (domain.SyncBundle, error) {
	return DecryptBundle(bundle, passphrase)
}

// ComputeConflicts lists entities that differ between the local workspace and remote.
func (c *Client) ComputeConflicts(localCols []domain.Collection, localReqs []domain.Request, localEnvs []domain.Environment, remote domain.SyncBundle) []domain.SyncConflict {
	return ComputeConflicts(localCols, localReqs, localEnvs, remote)
}
