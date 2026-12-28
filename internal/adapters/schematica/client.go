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
	"strconv"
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
	method  string
	baseURL string
	path    string
	token   string
	payload any
	// etag, when set, is sent as If-Match: the version of the document the write is made against.
	etag     string
	maxBytes int64
}

// do validates the endpoint, sends the request with the bearer token, maps HTTP errors to a
// uniform message and returns the size-limited response body.
func (c *Client) do(ctx context.Context, cl call) (status int, body []byte, err error) {
	status, _, body, err = c.doRaw(ctx, cl)

	return status, body, err
}

// doRaw is do that also returns the response headers, for the ETag a write must send back.
func (c *Client) doRaw(ctx context.Context, cl call) (status int, header http.Header, body []byte, err error) {
	if _, err := httpguard.RequireSecureURL(cl.baseURL); err != nil {
		return 0, nil, nil, err
	}

	target := strings.TrimRight(strings.TrimSpace(cl.baseURL), "/") + cl.path

	var reader io.Reader
	if cl.payload != nil {
		raw, err := json.Marshal(cl.payload)
		if err != nil {
			return 0, nil, nil, err
		}

		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, cl.method, target, reader)
	if err != nil {
		return 0, nil, nil, err
	}

	if cl.payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if cl.token != "" {
		req.Header.Set("Authorization", "Bearer "+cl.token)
	}

	if cl.etag != "" {
		req.Header.Set("If-Match", cl.etag)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}

	defer resp.Body.Close()

	limit := cl.maxBytes
	if limit <= 0 {
		limit = maxJSONBytes
	}

	body, err = io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return resp.StatusCode, resp.Header, nil, err
	}

	if int64(len(body)) > limit {
		return resp.StatusCode, resp.Header, nil, fmt.Errorf("schematica response from %s exceeds the %d MiB limit", req.URL.Host, limit>>20)
	}

	return resp.StatusCode, resp.Header, body, nil
}

// doOK is do plus a status check: any HTTP status >= 400 becomes an error naming the host,
// the operation and a short excerpt of the response body.
func (c *Client) doOK(ctx context.Context, op string, cl call) ([]byte, error) {
	status, body, err := c.do(ctx, cl)
	if err != nil {
		return nil, err
	}

	if status >= 400 {
		return nil, failure(op, cl.baseURL, status, body)
	}

	return body, nil
}

// failure is the error for an answer of HTTP 400 or more: the host, the operation, the status and
// what the server said. A Schematica error body says it in its "message", which is used when there
// is one, instead of the raw JSON around it.
func failure(op, baseURL string, status int, body []byte) error {
	msg := fmt.Sprintf("schematica %s on %s returned HTTP %d", op, hostOf(baseURL), status)

	said := serverMessage(body)
	if said == "" {
		said = httpguard.Snippet(body[:min(len(body), maxErrorSnippets)])
	}

	if said != "" {
		msg += ": " + said
	}

	return errors.New(msg)
}

// serverMessage is the "message" of a Schematica error body, or "" when the body is not one.
func serverMessage(body []byte) string {
	var envelope struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return ""
	}

	return strings.TrimSpace(envelope.Message)
}

func hostOf(base string) string {
	if u, err := url.Parse(base); err == nil && u.Host != "" {
		return u.Host
	}

	return base
}

// apiPrefix is where a Schematica 3 server keeps its HTTP API.
const apiPrefix = "/api/v3"

// projectPageSize is the most a Schematica list returns at once; pages are read until the last.
const (
	projectPageSize = 100
	maxProjectPages = 50
)

// CheckHealth verifies that a Schematica 3 server answers at baseURL and, when a token is given,
// that it accepts the token. A server that is up but not usable says why in the error.
func (c *Client) CheckHealth(ctx context.Context, baseURL string, token string) (bool, error) {
	host := hostOf(baseURL)

	status, body, err := c.do(ctx, call{method: http.MethodGet, baseURL: baseURL, path: apiPrefix + "/health", token: token})
	if err != nil {
		return false, err
	}

	if status < 200 || status >= 300 {
		return false, fmt.Errorf("%s answered HTTP %d at %s/health: is it a Schematica 3 server?", host, status, apiPrefix)
	}

	var health struct {
		Service string `json:"service"`
	}
	if err := json.Unmarshal(body, &health); err != nil || health.Service != "Schematica" {
		return false, fmt.Errorf("%s answers, but not as a Schematica server", host)
	}

	if token == "" {
		return true, nil
	}

	status, _, err = c.do(ctx, call{method: http.MethodGet, baseURL: baseURL, path: apiPrefix + "/auth/me", token: token})
	if err != nil {
		return false, err
	}

	switch {
	case status == http.StatusUnauthorized:
		return false, sentence("Schematica at %s did not accept the token: it may be wrong, expired or revoked", host)
	case status >= 400:
		return false, sentence("Schematica at %s answered HTTP %d when checking the token", host, status)
	}

	return true, nil
}

// ListProjects fetches the projects the token can see, reading every page.
func (c *Client) ListProjects(ctx context.Context, baseURL string, token string) ([]domain.SchematicaProject, error) {
	type listed struct {
		ID          string  `json:"id"`
		Name        string  `json:"name"`
		Description *string `json:"description"`
		// OperationCount is how many operations the current document holds; 0 before one is imported.
		OperationCount int `json:"operationCount"`
	}

	var page struct {
		Items []listed `json:"items"`
		Meta  struct {
			TotalPages int `json:"totalPages"`
		} `json:"meta"`
	}

	projects := make([]domain.SchematicaProject, 0)

	for number := 1; number <= maxProjectPages; number++ {
		body, err := c.doOK(ctx, "list projects", call{
			method:  http.MethodGet,
			baseURL: baseURL,
			path:    fmt.Sprintf("%s/projects?pageSize=%d&page=%d", apiPrefix, projectPageSize, number),
			token:   token,
		})
		if err != nil {
			return nil, err
		}

		page.Items = nil
		if err := json.Unmarshal(body, &page); err != nil {
			return nil, fmt.Errorf("schematica project list from %s is not in the expected shape: %w", hostOf(baseURL), err)
		}

		for _, p := range page.Items {
			description := ""
			if p.Description != nil {
				description = *p.Description
			}

			projects = append(projects, domain.SchematicaProject{
				ID:            p.ID,
				Name:          p.Name,
				Description:   description,
				SpecURL:       projectPath(p.ID) + "/api-document",
				EndpointCount: p.OperationCount,
			})
		}

		if number >= page.Meta.TotalPages {
			break
		}
	}

	return projects, nil
}

// PullProjectContract downloads a Schematica project's current OpenAPI document and parses it into
// TAPA entities. Every request is tagged with the endpoint it came from, so notes and drift can
// find it again.
func (c *Client) PullProjectContract(ctx context.Context, baseURL, projectID, token string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	body, err := c.doOK(ctx, "pull contract", call{
		method:   http.MethodGet,
		baseURL:  baseURL,
		path:     projectPath(projectID) + "/api-document",
		token:    token,
		maxBytes: maxSpecBytes,
	})
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	var summary struct {
		RawDocument json.RawMessage `json:"rawDocument"`
	}
	if err := json.Unmarshal(body, &summary); err != nil || len(summary.RawDocument) == 0 {
		return domain.Collection{}, nil, nil, nil, fmt.Errorf("schematica project %s from %s carries no OpenAPI document", projectID, hostOf(baseURL))
	}

	col, folders, reqs, env, err := openapi.ParseSpec(summary.RawDocument, "Schematica: "+projectID)
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	for i := range reqs {
		reqs[i].SchematicaEndpointID = endpointID(reqs[i])
	}

	return col, folders, reqs, env, nil
}

// endpointPrefixes are what the OpenAPI parser puts before an operation's path in a request URL.
var endpointPrefixes = []string{"{{baseUrl}}", "https://api.example.com"}

// endpointID names an operation the way Schematica does: its method and path template.
func endpointID(r domain.Request) string {
	path := r.URL

	for _, prefix := range endpointPrefixes {
		if strings.HasPrefix(path, prefix) {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}

	return string(r.Method) + " " + path
}

func projectPath(projectID string) string {
	return apiPrefix + "/projects/" + url.PathEscape(projectID)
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
		} else if l := localBySig[sig]; l.LifecycleStatus != r.LifecycleStatus || l.Body != r.Body || l.Name != r.Name || l.BodyFormat != r.BodyFormat || len(l.Headers) != len(r.Headers) || len(l.QueryParams) != len(r.QueryParams) || formFieldNames(l) != formFieldNames(r) {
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

// formFieldNames lists the fields of a form body in order, so a field that was added, removed or
// renamed in the contract shows as a change.
func formFieldNames(r domain.Request) string {
	names := make([]string, 0, len(r.FormData))
	for _, f := range r.FormData {
		names = append(names, f.FieldType+":"+f.Key)
	}

	return strings.Join(names, ",")
}

// PushExampleFeedback adds a saved response to the endpoint's responses in Schematica, as a named
// example under its status code and media type. The example is scrubbed of credentials first. It
// needs a token whose account may edit the project's document. When the endpoint has no response for
// that status code yet, one is created.
func (c *Client) PushExampleFeedback(
	ctx context.Context,
	baseURL, projectID, endpointID, token string,
	ex domain.RequestExample,
) error {
	method, path, err := splitEndpoint(endpointID)
	if err != nil {
		return err
	}

	statusCode, err := responseStatus(ex.StatusCode)
	if err != nil {
		return err
	}

	ex = redact.ScrubExample(ex)
	mediaType, value := exampleBody(ex)
	name := strings.TrimSpace(ex.Name)

	if name == "" {
		name = "TAPA " + statusCode
	}

	etag, err := c.documentETag(ctx, baseURL, projectID, token)
	if err != nil {
		return err
	}

	responses := projectPath(projectID) + "/api-document/operation-responses/" + strings.ToLower(method)
	query := "?" + url.Values{"path": {path}}.Encode()
	put := call{
		method:   http.MethodPut,
		baseURL:  baseURL,
		path:     responses + "/" + url.PathEscape(statusCode) + "/examples" + query,
		token:    token,
		payload:  map[string]any{"mediaType": mediaType, "name": name, "value": value},
		etag:     etag,
		maxBytes: maxNoteBytes,
	}

	status, _, body, err := c.doRaw(ctx, put)
	if err != nil {
		return err
	}

	if status == http.StatusNotFound && strings.Contains(string(body), "Response was not found") {
		create := call{
			method:  http.MethodPost,
			baseURL: baseURL,
			path:    responses + query,
			token:   token,
			payload: map[string]string{"statusCode": statusCode, "description": "Observed in TAPA."},
			etag:    etag,
		}

		var header http.Header

		status, header, body, err = c.doRaw(ctx, create)
		if err != nil {
			return err
		}

		if status == http.StatusPreconditionFailed {
			return ErrDocumentChanged
		}

		if status >= 400 {
			return failure("create response", baseURL, status, body)
		}

		put.etag = header.Get("ETag")

		status, _, body, err = c.doRaw(ctx, put)
		if err != nil {
			return err
		}

		if status == http.StatusPreconditionFailed {
			return fmt.Errorf("%w The response for HTTP %s was already added, so pushing again only adds the example", ErrDocumentChanged, statusCode)
		}
	}

	if status == http.StatusPreconditionFailed {
		return ErrDocumentChanged
	}

	if status >= 400 {
		return failure("push example", baseURL, status, body)
	}

	return nil
}

// message is an error whose text is written for the person reading it, so it starts with a capital
// and ends as a sentence does, which an error string made by errors.New may not.
type message string

func (m message) Error() string { return string(m) }

func sentence(format string, args ...any) error { return message(fmt.Sprintf(format, args...)) }

// ErrDocumentChanged is what a push says when Schematica refused it because the document moved on
// between TAPA reading its version and writing: someone else edited it. Nothing was overwritten.
var ErrDocumentChanged error = message("Someone else edited this API in Schematica a moment ago, so your push was rejected and nothing was changed. Push again to send it against their latest version.")

// documentETag reads the version of a project's current document, which a write must quote.
func (c *Client) documentETag(ctx context.Context, baseURL, projectID, token string) (string, error) {
	status, header, body, err := c.doRaw(ctx, call{
		method:   http.MethodGet,
		baseURL:  baseURL,
		path:     projectPath(projectID) + "/api-document",
		token:    token,
		maxBytes: maxSpecBytes,
	})
	if err != nil {
		return "", err
	}

	if status >= 400 {
		return "", failure("read document", baseURL, status, body)
	}

	etag := header.Get("ETag")
	if etag == "" {
		return "", fmt.Errorf("schematica at %s did not say which version of the document this is", hostOf(baseURL))
	}

	return etag, nil
}

// responseStatus is the status code as OpenAPI writes it: three digits, or "default" for none.
func responseStatus(code int) (string, error) {
	switch {
	case code == 0:
		return "default", nil
	case code >= 100 && code <= 599:
		return strconv.Itoa(code), nil
	default:
		return "", fmt.Errorf("HTTP %d is not a status code Schematica can hold", code)
	}
}

// exampleBody picks the media type of a saved response from its Content-Type, and the example value:
// the parsed document for JSON, the text itself otherwise.
func exampleBody(ex domain.RequestExample) (mediaType string, value any) {
	mediaType = "application/json"

	for _, h := range ex.Headers {
		// A response header is not a row that can be switched off, whatever its flag says.
		if strings.EqualFold(h.Key, "Content-Type") {
			if base, _, _ := strings.Cut(h.Value, ";"); strings.Contains(base, "/") {
				mediaType = strings.ToLower(strings.TrimSpace(base))
			}
		}
	}

	if strings.Contains(mediaType, "json") {
		var parsed any
		if err := json.Unmarshal([]byte(ex.Body), &parsed); err == nil {
			return mediaType, parsed
		}
	}

	return mediaType, ex.Body
}

// commentsPath is a project's comment threads.
func commentsPath(projectID string) string {
	return projectPath(projectID) + "/comments"
}

// splitEndpoint reads an endpoint ID, "GET /pets/{id}", back into its method and path.
func splitEndpoint(endpointID string) (method, path string, err error) {
	method, path, ok := strings.Cut(strings.TrimSpace(endpointID), " ")
	if !ok || method == "" || !strings.HasPrefix(path, "/") {
		return "", "", errors.New("this request was not pulled from Schematica, so it has no endpoint there: pull the project again")
	}

	return strings.ToUpper(method), path, nil
}

// thread is the part of a Schematica comment thread that becomes a note.
type thread struct {
	ID     string `json:"id"`
	Body   string `json:"body"`
	Author struct {
		DisplayName string `json:"displayName"`
	} `json:"author"`
	CreatedAt time.Time `json:"createdAt"`
}

func (t thread) note() domain.SchematicaNote {
	return domain.SchematicaNote{ID: t.ID, Author: t.Author.DisplayName, Body: t.Body, CreatedAt: t.CreatedAt}
}

// ListNotes fetches the notes on an operation of a Schematica project, resolved ones included.
func (c *Client) ListNotes(ctx context.Context, baseURL, projectID, endpointID, token string) ([]domain.SchematicaNote, error) {
	method, path, err := splitEndpoint(endpointID)
	if err != nil {
		return nil, err
	}

	query := url.Values{"kind": {"api_operation"}, "method": {method}, "path": {path}, "includeResolved": {"true"}}

	body, err := c.doOK(ctx, "list notes", call{
		method:  http.MethodGet,
		baseURL: baseURL,
		path:    commentsPath(projectID) + "?" + query.Encode(),
		token:   token,
	})
	if err != nil {
		return nil, err
	}

	var list struct {
		Items []thread `json:"items"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("schematica notes from %s are not in the expected shape: %w", hostOf(baseURL), err)
	}

	notes := make([]domain.SchematicaNote, 0, len(list.Items))
	for _, t := range list.Items {
		notes = append(notes, t.note())
	}

	return notes, nil
}

// PostNote adds a note to an operation of a Schematica project. It needs a token whose account may
// comment there.
func (c *Client) PostNote(ctx context.Context, baseURL, projectID, endpointID, token, body string) (domain.SchematicaNote, error) {
	method, path, err := splitEndpoint(endpointID)
	if err != nil {
		return domain.SchematicaNote{}, err
	}

	raw, err := c.doOK(ctx, "post note", call{
		method:   http.MethodPost,
		baseURL:  baseURL,
		path:     commentsPath(projectID),
		token:    token,
		payload:  map[string]string{"kind": "api_operation", "method": method, "path": path, "body": body},
		maxBytes: maxNoteBytes,
	})
	if err != nil {
		return domain.SchematicaNote{}, err
	}

	var created thread
	if err := json.Unmarshal(raw, &created); err != nil {
		return domain.SchematicaNote{}, err
	}

	return created.note(), nil
}
