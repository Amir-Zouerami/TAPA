package schematica

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync/httpguard"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/openapi"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

const (
	maxJSONBytes     = 10 << 20
	maxSpecBytes     = 10 << 20
	maxNoteBytes     = 5 << 20
	maxErrorSnippets = 2 << 10
)

// Client connects to a self-hosted Schematica instance to check health, discover projects,
// pull OpenAPI contracts, and compute contract drift diffs.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a Schematica HTTP client.
func NewClient() *Client {
	return &Client{httpClient: httpguard.NewClient(12 * time.Second)}
}

// call describes one authenticated request against a Schematica instance.
type call struct {
	method   string
	baseURL  string
	path     string
	token    string
	payload  any
	maxBytes int64
}

// do validates the endpoint, sends the request with the bearer token, maps HTTP errors to a
// uniform message and returns the size-limited response body.
func (c *Client) do(ctx context.Context, cl call) (status int, body []byte, err error) {
	if _, err := httpguard.RequireSecureURL(cl.baseURL); err != nil {
		return 0, nil, err
	}

	target := strings.TrimRight(strings.TrimSpace(cl.baseURL), "/") + cl.path

	var reader io.Reader
	if cl.payload != nil {
		raw, err := json.Marshal(cl.payload)
		if err != nil {
			return 0, nil, err
		}

		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, cl.method, target, reader)
	if err != nil {
		return 0, nil, err
	}

	if cl.payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if cl.token != "" {
		req.Header.Set("Authorization", "Bearer "+cl.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, err
	}

	defer resp.Body.Close()

	limit := cl.maxBytes
	if limit <= 0 {
		limit = maxJSONBytes
	}

	body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return resp.StatusCode, nil, err
	}

	if int64(len(body)) > limit {
		return resp.StatusCode, nil, fmt.Errorf("schematica response from %s exceeds the %d MiB limit", req.URL.Host, limit>>20)
	}

	return resp.StatusCode, body, nil
}

// doOK is do plus a status check: any HTTP status >= 400 becomes an error naming the host,
// the operation and a short excerpt of the response body.
func (c *Client) doOK(ctx context.Context, op string, cl call) ([]byte, error) {
	status, body, err := c.do(ctx, cl)
	if err != nil {
		return nil, err
	}

	if status >= 400 {
		msg := fmt.Sprintf("schematica %s on %s returned HTTP %d", op, hostOf(cl.baseURL), status)
		if s := httpguard.Snippet(body[:min(len(body), maxErrorSnippets)]); s != "" {
			msg += ": " + s
		}

		return nil, errors.New(msg)
	}

	return body, nil
}

func hostOf(base string) string {
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return u.Host
	}

	return base
}

// CheckHealth verifies reachability of a Schematica instance.
func (c *Client) CheckHealth(ctx context.Context, baseURL string, token string) (bool, error) {
	status, _, err := c.do(ctx, call{method: http.MethodGet, baseURL: baseURL, path: "/api/health", token: token})
	if err != nil {
		return false, err
	}

	return status >= 200 && status < 300, nil
}

// ListProjects fetches available Schematica projects from the instance.
func (c *Client) ListProjects(ctx context.Context, baseURL string, token string) ([]domain.SchematicaProject, error) {
	body, err := c.doOK(ctx, "list projects", call{method: http.MethodGet, baseURL: baseURL, path: "/api/projects", token: token})
	if err != nil {
		return nil, err
	}

	var projects []domain.SchematicaProject
	if err := json.Unmarshal(body, &projects); err != nil {
		return nil, err
	}

	return projects, nil
}

// PullProjectContract downloads a Schematica project's OpenAPI spec and parses it into TAPA entities.
func (c *Client) PullProjectContract(ctx context.Context, baseURL, projectID, token string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	body, err := c.doOK(ctx, "pull contract", call{
		method:   http.MethodGet,
		baseURL:  baseURL,
		path:     "/api/projects/" + url.PathEscape(projectID) + "/openapi.json",
		token:    token,
		maxBytes: maxSpecBytes,
	})
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	return openapi.ParseSpec(body, "Schematica: "+projectID)
}

// DiffRequests computes contract drift between existing local requests and newly pulled remote requests.
func (c *Client) DiffRequests(local []domain.Request, remote []domain.Request) []domain.ContractDiffEntry {
	return DiffRequests(local, remote)
}

// DiffRequests is the client-independent form of Client.DiffRequests.
func DiffRequests(local []domain.Request, remote []domain.Request) []domain.ContractDiffEntry {
	localBySig := make(map[string]domain.Request, len(local))
	for _, r := range local {
		localBySig[string(r.Method)+" "+r.URL] = r
	}

	remoteBySig := make(map[string]domain.Request, len(remote))
	for _, r := range remote {
		remoteBySig[string(r.Method)+" "+r.URL] = r
	}

	diffs := make([]domain.ContractDiffEntry, 0)
	for sig, r := range remoteBySig {
		if _, exists := localBySig[sig]; !exists {
			diffs = append(diffs, domain.ContractDiffEntry{
				Kind:    "added",
				Method:  string(r.Method),
				Path:    r.URL,
				Summary: "New endpoint: " + r.Name,
			})
		} else if l := localBySig[sig]; l.LifecycleStatus != r.LifecycleStatus || l.Body != r.Body || l.Name != r.Name || l.BodyFormat != r.BodyFormat || len(l.Headers) != len(r.Headers) || len(l.QueryParams) != len(r.QueryParams) {
			diffs = append(diffs, domain.ContractDiffEntry{
				Kind:    "changed",
				Method:  string(r.Method),
				Path:    r.URL,
				Summary: fmt.Sprintf("Updated (%s -> %s)", l.LifecycleStatus, r.LifecycleStatus),
			})
		}
	}

	for sig, l := range localBySig {
		if _, exists := remoteBySig[sig]; !exists {
			diffs = append(diffs, domain.ContractDiffEntry{
				Kind:    "removed",
				Method:  string(l.Method),
				Path:    l.URL,
				Summary: "Removed from remote contract",
			})
		}
	}

	return diffs
}

// PushExampleFeedback uploads a scrubbed response example back to a Schematica project
// so documentation reflects verified real HTTP responses without leaking auth headers.
func (c *Client) PushExampleFeedback(
	ctx context.Context,
	baseURL, projectID, endpointID, token string,
	ex domain.RequestExample,
) error {
	payload := map[string]any{
		"name":       ex.Name,
		"statusCode": ex.StatusCode,
		"headers":    scrubExampleHeaders(ex.Headers),
		"body":       ex.Body,
	}

	_, err := c.doOK(ctx, "push example", call{
		method:  http.MethodPost,
		baseURL: baseURL,
		path:    endpointPath(projectID, endpointID, "examples"),
		token:   token,
		payload: payload,
	})

	return err
}

// scrubExampleHeaders masks credential-bearing headers with the shared sensitive-header rules.
func scrubExampleHeaders(headers []domain.KeyValue) []domain.KeyValue {
	scrubbed := redact.ScrubVariables(headers)
	if scrubbed == nil {
		return []domain.KeyValue{}
	}

	return scrubbed
}

// ListNotes fetches comments/notes attached to an endpoint on a Schematica instance.
func (c *Client) ListNotes(ctx context.Context, baseURL, projectID, endpointID, token string) ([]domain.SchematicaNote, error) {
	body, err := c.doOK(ctx, "list notes", call{
		method:  http.MethodGet,
		baseURL: baseURL,
		path:    endpointPath(projectID, endpointID, "notes"),
		token:   token,
	})
	if err != nil {
		return nil, err
	}

	var notes []domain.SchematicaNote
	if err := json.Unmarshal(body, &notes); err != nil {
		return nil, err
	}

	return notes, nil
}

// PostNote posts a markdown note/mention onto a Schematica endpoint.
func (c *Client) PostNote(ctx context.Context, baseURL, projectID, endpointID, token, body string) (domain.SchematicaNote, error) {
	raw, err := c.doOK(ctx, "post note", call{
		method:   http.MethodPost,
		baseURL:  baseURL,
		path:     endpointPath(projectID, endpointID, "notes"),
		token:    token,
		payload:  map[string]string{"body": body},
		maxBytes: maxNoteBytes,
	})
	if err != nil {
		return domain.SchematicaNote{}, err
	}

	var note domain.SchematicaNote
	if err := json.Unmarshal(raw, &note); err != nil {
		return domain.SchematicaNote{}, err
	}

	return note, nil
}

func endpointPath(projectID, endpointID, leaf string) string {
	return fmt.Sprintf("/api/projects/%s/endpoints/%s/%s", url.PathEscape(projectID), url.PathEscape(endpointID), leaf)
}
