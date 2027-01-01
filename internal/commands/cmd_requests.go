package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type requestSummary struct {
	ID           string `json:"id"`
	CollectionID string `json:"collectionId"`
	FolderID     string `json:"folderId,omitempty"`
	Name         string `json:"name"`
	Method       string `json:"method"`
	URL          string `json:"url"`
}

type requestListInput struct {
	workspaceArg
	CollectionID string `json:"collectionId,omitempty" jsonschema:"Optional collection ID filter"`
}

type requestCreateInput struct {
	workspaceArg
	CollectionID string             `json:"collectionId" jsonschema:"Collection ID"`
	FolderID     string             `json:"folderId,omitempty" jsonschema:"Optional folder ID"`
	Name         string             `json:"name" jsonschema:"Request name"`
	Description  string             `json:"description,omitempty" jsonschema:"Optional description"`
	Method       string             `json:"method" jsonschema:"HTTP method (GET, QUERY, POST, PUT, PATCH, DELETE, OPTIONS, HEAD)"`
	URL          string             `json:"url" jsonschema:"Request URL (may include {{variables}})"`
	QueryParams  []kvInput          `json:"queryParams,omitempty" jsonschema:"Optional query parameters"`
	PathParams   []kvInput          `json:"pathParams,omitempty" jsonschema:"Optional path parameters for :name segments"`
	Headers      []kvInput          `json:"headers,omitempty" jsonschema:"Optional headers"`
	Auth         *domain.AuthConfig `json:"auth,omitempty" jsonschema:"Optional authentication (type none, bearer, basic, apikey, oauth2, digest or aws)"`
	Body         string             `json:"body,omitempty" jsonschema:"Optional request body"`
	BodyFormat   string             `json:"bodyFormat,omitempty" jsonschema:"Optional body format (none, json, raw, xml, graphql, form-data, x-www-form-urlencoded)"`
	TestScript   string             `json:"testScript,omitempty" jsonschema:"Optional test script using Tapa.test / Tapa.expect"`
}

type requestUpdateInput struct {
	workspaceArg
	ID              string             `json:"id" jsonschema:"Request ID"`
	Name            *string            `json:"name,omitempty" jsonschema:"New name"`
	Description     *string            `json:"description,omitempty" jsonschema:"New description"`
	Method          *string            `json:"method,omitempty" jsonschema:"New HTTP method"`
	URL             *string            `json:"url,omitempty" jsonschema:"New URL"`
	QueryParams     *[]kvInput         `json:"queryParams,omitempty" jsonschema:"Replace the query parameters; send the redaction marker back to keep a stored secret"`
	PathParams      *[]kvInput         `json:"pathParams,omitempty" jsonschema:"Replace the path parameters"`
	Headers         *[]kvInput         `json:"headers,omitempty" jsonschema:"Replace the headers; send the redaction marker back to keep a stored secret"`
	Cookies         *[]kvInput         `json:"cookies,omitempty" jsonschema:"Replace the cookies sent with the request"`
	Auth            *domain.AuthConfig `json:"auth,omitempty" jsonschema:"Replace the authentication; send the redaction marker back to keep a stored credential"`
	Body            *string            `json:"body,omitempty" jsonschema:"New request body"`
	BodyFormat      *string            `json:"bodyFormat,omitempty" jsonschema:"New body format"`
	TimeoutMs       *int               `json:"timeoutMs,omitempty" jsonschema:"Timeout in milliseconds"`
	FollowRedirects *bool              `json:"followRedirects,omitempty" jsonschema:"Follow redirects"`
	TestScript      *string            `json:"testScript,omitempty" jsonschema:"New test script"`
	PreScript       *string            `json:"preScript,omitempty" jsonschema:"New pre-request script"`
}

type requestExecuteInput struct {
	workspaceArg
	RequestID     string `json:"requestId" jsonschema:"Saved request ID"`
	EnvironmentID string `json:"environmentId,omitempty" jsonschema:"Optional environment ID or name"`
}

type requestSendInput struct {
	workspaceArg
	Method        string            `json:"method" jsonschema:"HTTP method (GET, QUERY, POST, PUT, PATCH, DELETE, OPTIONS, HEAD)"`
	URL           string            `json:"url" jsonschema:"Target URL"`
	EnvironmentID string            `json:"environmentId,omitempty" jsonschema:"Optional environment ID or name"`
	Headers       map[string]string `json:"headers,omitempty" jsonschema:"Optional key/value header map"`
	Body          string            `json:"body,omitempty" jsonschema:"Optional request body"`
}

func requestCommands() []Command {
	return []Command{
		Define("requests_list", "List saved requests, optionally filtered by collectionId (secrets redacted).", `{"collectionId":"col-123"}`, domain.AgentScopeRead, handleRequestsList),
		Define("requests_get", "Get a saved request by ID (headers, auth, URL credentials and body secrets redacted).", `{"id":"req-123"}`, domain.AgentScopeRead, handleRequestsGet),
		Define("requests_create", "Create a new HTTP request inside a collection (supports GET, QUERY, POST, PUT, PATCH, DELETE, OPTIONS, HEAD).", `{"collectionId":"col-123","name":"Search users","method":"QUERY","url":"{{baseUrl}}/users"}`, domain.AgentScopeEdit, handleRequestsCreate),
		Define("requests_update", "Update fields on an existing saved request.", `{"id":"req-123","url":"{{baseUrl}}/v2/users"}`, domain.AgentScopeEdit, handleRequestsUpdate),
		Define("requests_duplicate", "Duplicate a saved request by ID.", `{"id":"req-123"}`, domain.AgentScopeEdit, handleRequestsDuplicate),
		Define("requests_delete", "Delete a saved request by ID.", `{"id":"req-123"}`, domain.AgentScopeEdit, handleRequestsDelete),
		Define("requests_execute", "Execute a saved request by ID with an optional environment ID/name, returning scrubbed status, timing, headers, body (capped at 64 KB), and scrubbed test assertions.", `{"requestId":"req-123","environmentId":"staging"}`, domain.AgentScopeExecute, handleRequestsExecute),
		Define("requests_send", "Send an ad-hoc HTTP request (including QUERY) and return a scrubbed, size-capped response.", `{"method":"GET","url":"https://httpbin.org/get","environmentId":"staging"}`, domain.AgentScopeExecute, handleRequestsSend),
	}
}

func handleRequestsList(ctx context.Context, r *Registry, _ CallContext, in requestListInput) ([]requestSummary, error) {
	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]requestSummary, 0, len(snap.Requests))
	for _, req := range snap.Requests {
		if in.CollectionID != "" && req.CollectionID != in.CollectionID {
			continue
		}
		items = append(items, requestSummary{
			ID:           req.ID,
			CollectionID: req.CollectionID,
			FolderID:     req.FolderID,
			Name:         req.Name,
			Method:       string(req.Method),
			URL:          redact.ScrubURL(req.URL),
		})
	}

	return items, nil
}

func handleRequestsGet(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.Request, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Request{}, usageErrorf("id is required; call requests_list first")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Request{}, err
	}

	for _, req := range snap.Requests {
		if req.ID == in.ID {
			return redact.ScrubRequestSecrets(req), nil
		}
	}

	return domain.Request{}, fmt.Errorf("request %q not found; call requests_list to see valid IDs", in.ID)
}

func handleRequestsCreate(ctx context.Context, r *Registry, _ CallContext, in requestCreateInput) (domain.Request, error) {
	if strings.TrimSpace(in.CollectionID) == "" || strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Method) == "" || strings.TrimSpace(in.URL) == "" {
		return domain.Request{}, usageErrorf("collectionId, name, method, and url are required")
	}

	bodyFmt := domain.BodyFormat(in.BodyFormat)
	if bodyFmt == "" {
		bodyFmt = domain.BodyNone
	}

	req := domain.Request{
		ID:              domain.NewID("req-"),
		CollectionID:    in.CollectionID,
		FolderID:        in.FolderID,
		Name:            in.Name,
		Description:     in.Description,
		Method:          domain.HTTPMethod(strings.ToUpper(in.Method)),
		URL:             in.URL,
		QueryParams:     kvFromInput(in.QueryParams),
		PathParams:      kvFromInput(in.PathParams),
		Headers:         kvFromInput(in.Headers),
		Body:            in.Body,
		BodyFormat:      bodyFmt,
		TestScript:      in.TestScript,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
	}
	if in.Auth != nil {
		req.Auth = *in.Auth
	}

	saved, err := r.svc.SaveRequest(ctx, req)
	if err != nil {
		return domain.Request{}, err
	}

	return redact.ScrubRequestSecrets(saved), nil
}

func applyRequestPatch(req *domain.Request, in requestUpdateInput) {
	if in.Name != nil {
		req.Name = *in.Name
	}
	if in.Description != nil {
		req.Description = *in.Description
	}
	if in.Method != nil {
		req.Method = domain.HTTPMethod(strings.ToUpper(*in.Method))
	}
	if in.URL != nil {
		req.URL = *in.URL
	}
	if in.QueryParams != nil {
		req.QueryParams = applyKVInput(req.QueryParams, *in.QueryParams)
	}
	if in.PathParams != nil {
		req.PathParams = applyKVInput(req.PathParams, *in.PathParams)
	}
	if in.Headers != nil {
		req.Headers = applyKVInput(req.Headers, *in.Headers)
	}
	if in.Cookies != nil {
		req.Cookies = applyKVInput(req.Cookies, *in.Cookies)
	}
	if in.Auth != nil {
		req.Auth = mergeAuthPlaceholders(req.Auth, *in.Auth)
	}
	if in.TimeoutMs != nil {
		req.TimeoutMs = *in.TimeoutMs
	}
	if in.FollowRedirects != nil {
		req.FollowRedirects = *in.FollowRedirects
	}
	if in.Body != nil {
		req.Body = *in.Body
	}
	if in.BodyFormat != nil {
		req.BodyFormat = domain.BodyFormat(*in.BodyFormat)
	}
	if in.TestScript != nil {
		req.TestScript = *in.TestScript
	}
	if in.PreScript != nil {
		req.PreRequestScript = *in.PreScript
	}
}

func handleRequestsUpdate(ctx context.Context, r *Registry, _ CallContext, in requestUpdateInput) (domain.Request, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Request{}, usageErrorf("id is required")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return domain.Request{}, err
	}

	for _, req := range snap.Requests {
		if req.ID != in.ID {
			continue
		}
		applyRequestPatch(&req, in)

		saved, err := r.svc.SaveRequest(ctx, req)
		if err != nil {
			return domain.Request{}, err
		}

		return redact.ScrubRequestSecrets(saved), nil
	}

	return domain.Request{}, fmt.Errorf("request %q not found", in.ID)
}

func handleRequestsDuplicate(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.Request, error) {
	if strings.TrimSpace(in.ID) == "" {
		return domain.Request{}, usageErrorf("id is required")
	}

	dup, err := r.svc.DuplicateRequest(ctx, in.ID)
	if err != nil {
		return domain.Request{}, err
	}

	return redact.ScrubRequestSecrets(dup), nil
}

func handleRequestsDelete(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
	if strings.TrimSpace(in.ID) == "" {
		return deletedOutput{}, usageErrorf("id is required")
	}

	if err := r.svc.DeleteRequest(ctx, in.ID); err != nil {
		return deletedOutput{}, err
	}

	return deletedOutput{Deleted: in.ID}, nil
}

func handleRequestsExecute(ctx context.Context, r *Registry, _ CallContext, in requestExecuteInput) (executionOutput, error) {
	if strings.TrimSpace(in.RequestID) == "" {
		return executionOutput{}, usageErrorf("requestId is required; call requests_list to find valid IDs")
	}

	snap, err := r.svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return executionOutput{}, err
	}

	for _, req := range snap.Requests {
		if req.ID != in.RequestID {
			continue
		}
		res, err := r.svc.ExecuteRequest(ctx, req, resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID), uuid.NewString())
		if err != nil {
			return executionOutput{}, err
		}

		return capExecutionResult(res), nil
	}

	return executionOutput{}, fmt.Errorf("request %q not found; call requests_list to see valid IDs", in.RequestID)
}

func handleRequestsSend(ctx context.Context, r *Registry, _ CallContext, in requestSendInput) (executionOutput, error) {
	if strings.TrimSpace(in.Method) == "" || strings.TrimSpace(in.URL) == "" {
		return executionOutput{}, usageErrorf("method and url are required")
	}

	hdrs := make([]domain.KeyValue, 0, len(in.Headers))
	i := 0
	for k, v := range in.Headers {
		hdrs = append(hdrs, domain.KeyValue{ID: fmt.Sprintf("agent-h-%d", i), Key: k, Value: v, Enabled: true})
		i++
	}

	bodyFmt := domain.BodyNone
	if in.Body != "" {
		trimmed := strings.TrimSpace(in.Body)
		if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
			bodyFmt = domain.BodyJSON
		} else {
			bodyFmt = domain.BodyRaw
		}
	}

	req := domain.Request{
		ID:              domain.NewID("agent-"),
		Name:            "Agent Send",
		Method:          domain.HTTPMethod(strings.ToUpper(in.Method)),
		URL:             in.URL,
		Headers:         hdrs,
		BodyFormat:      bodyFmt,
		Body:            in.Body,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
	}

	res, err := r.svc.ExecuteRequest(ctx, req, resolveEnvIDByNameOrID(ctx, r, in.EnvironmentID), uuid.NewString())
	if err != nil {
		return executionOutput{}, err
	}

	return capExecutionResult(res), nil
}
