package openapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"go.yaml.in/yaml/v3"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// ParseSpec parses raw OpenAPI 3.0/3.1 JSON or YAML bytes into a TAPA Collection,
// tag-grouped Folders, Requests, and a suggested Environment from server URLs.
func ParseSpec(raw []byte, sourceName string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	doc, err := libopenapi.NewDocument(raw)
	if err != nil {
		return domain.Collection{}, nil, nil, nil, fmt.Errorf("parse openapi document: %w", err)
	}

	v3Model, err := doc.BuildV3Model()
	if err != nil && v3Model == nil {
		return domain.Collection{}, nil, nil, nil, fmt.Errorf("build openapi v3 model: %w", err)
	}
	if v3Model == nil {
		return domain.Collection{}, nil, nil, nil, fmt.Errorf("openapi v3 model could not be constructed")
	}

	model := v3Model.Model
	colID := domain.NewID("col-")
	title, desc := extractSpecMeta(&model, sourceName)
	now := time.Now().UTC()

	baseURL, env := extractBaseServer(&model, title, now)
	col := domain.Collection{ID: colID, Name: title, Description: desc, UpdatedAt: now}

	if model.Paths == nil || model.Paths.PathItems == nil {
		return col, nil, nil, env, nil
	}

	folders, requests := parseSpecPaths(&model, colID, baseURL, now)
	return col, folders, requests, env, nil
}

func extractSpecMeta(model *v3.Document, sourceName string) (string, string) {
	title, desc := sourceName, ""
	if model.Info != nil {
		if model.Info.Title != "" {
			title = model.Info.Title
		}
		desc = model.Info.Description
	}
	if title == "" {
		title = "Imported OpenAPI"
	}

	return title, desc
}

func extractBaseServer(model *v3.Document, title string, now time.Time) (string, *domain.Environment) {
	if len(model.Servers) == 0 || model.Servers[0] == nil {
		return "", nil
	}

	baseURL := strings.TrimRight(model.Servers[0].URL, "/")
	env := &domain.Environment{
		ID:   domain.NewID("env-"),
		Name: title + " Server",
		Variables: []domain.KeyValue{
			{ID: domain.NewID("v-"), Key: "baseUrl", Value: baseURL, Enabled: true},
		},
		UpdatedAt: now,
	}

	return baseURL, env
}

func parseSpecPaths(model *v3.Document, colID, baseURL string, now time.Time) ([]domain.Folder, []domain.Request) {
	folderByTag := make(map[string]domain.Folder)
	var folders []domain.Folder
	var requests []domain.Request

	urlPrefix := "{{baseUrl}}"
	if baseURL == "" {
		urlPrefix = "https://api.example.com"
	}

	ensureFolder := func(tag string) string {
		if f, ok := folderByTag[tag]; ok {
			return f.ID
		}
		f := domain.Folder{
			ID:           domain.NewID("fld-"),
			CollectionID: colID,
			Name:         tag,
			Position:     len(folders),
			UpdatedAt:    now,
		}
		folderByTag[tag] = f
		folders = append(folders, f)
		return f.ID
	}

	for pathPair := model.Paths.PathItems.First(); pathPair != nil; pathPair = pathPair.Next() {
		item := pathPair.Value()
		if item == nil || item.GetOperations() == nil {
			continue
		}
		pathStr := pathPair.Key()
		for opPair := item.GetOperations().First(); opPair != nil; opPair = opPair.Next() {
			op := opPair.Value()
			if op == nil {
				continue
			}

			folderID := ""
			if len(op.Tags) > 0 && op.Tags[0] != "" {
				folderID = ensureFolder(op.Tags[0])
			}

			req := buildSpecRequest(model, item, op, colID, folderID, strings.ToUpper(opPair.Key()), urlPrefix+pathStr, len(requests), now)
			requests = append(requests, req)
		}
	}

	return folders, requests
}

func buildSpecRequest(
	model *v3.Document,
	item *v3.PathItem,
	op *v3.Operation,
	colID, folderID, methodStr, fullURL string,
	position int,
	now time.Time,
) domain.Request {
	reqName := op.Summary
	if reqName == "" {
		reqName = op.OperationId
	}
	if reqName == "" {
		reqName = methodStr + " " + fullURL
	}

	queryParams, pathParams, headers := mergeSpecParams(item.Parameters, op.Parameters)
	bodyFormat, body, bodyHeaders := extractSpecBody(op.RequestBody)
	headers = append(headers, bodyHeaders...)

	lifecycle := "Published"
	if op.Deprecated != nil && *op.Deprecated {
		lifecycle = "Deprecated"
	}

	return domain.Request{
		ID:              domain.NewID("req-"),
		CollectionID:    colID,
		FolderID:        folderID,
		Name:            reqName,
		Description:     op.Description,
		Method:          domain.HTTPMethod(methodStr),
		URL:             fullURL,
		QueryParams:     queryParams,
		PathParams:      pathParams,
		Headers:         headers,
		Auth:            authForOperation(model, op),
		BodyFormat:      bodyFormat,
		Body:            body,
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		Position:        position,
		LifecycleStatus: lifecycle,
		ResponseSchema:  responseSchemaJSON(op),
		UpdatedAt:       now,
	}
}

func mergeSpecParams(pathLevel, opLevel []*v3.Parameter) ([]domain.KeyValue, []domain.KeyValue, []domain.KeyValue) {
	// Keep declaration order (path-level first, operation-level overriding) so imports are deterministic.
	var merged []*v3.Parameter
	paramIdx := make(map[string]int)
	addParam := func(p *v3.Parameter) {
		if p == nil {
			return
		}
		key := strings.ToLower(p.In) + ":" + p.Name
		if i, ok := paramIdx[key]; ok {
			merged[i] = p
			return
		}
		paramIdx[key] = len(merged)
		merged = append(merged, p)
	}

	for _, p := range pathLevel {
		addParam(p)
	}
	for _, p := range opLevel {
		addParam(p)
	}

	var queryParams, pathParams, headers []domain.KeyValue
	for _, p := range merged {
		kv := domain.KeyValue{
			ID:          domain.NewID("kv-"),
			Key:         p.Name,
			Enabled:     p.Required != nil && *p.Required,
			Description: p.Description,
		}
		switch strings.ToLower(p.In) {
		case "query":
			queryParams = append(queryParams, kv)
		case "path":
			kv.Enabled = true
			pathParams = append(pathParams, kv)
		case "header":
			headers = append(headers, kv)
		}
	}

	return queryParams, pathParams, headers
}

func extractSpecBody(rb *v3.RequestBody) (domain.BodyFormat, string, []domain.KeyValue) {
	if rb == nil || rb.Content == nil {
		return domain.BodyNone, "", nil
	}

	if mt, ok := rb.Content.Get("application/json"); ok && mt != nil {
		return domain.BodyJSON, extractSampleJSON(mt), []domain.KeyValue{{
			ID:      domain.NewID("hd-"),
			Key:     "Content-Type",
			Value:   "application/json",
			Enabled: true,
		}}
	}
	if mt, ok := rb.Content.Get("application/x-www-form-urlencoded"); ok && mt != nil {
		return domain.BodyURLEncoded, "", nil
	}
	if mt, ok := rb.Content.Get("multipart/form-data"); ok && mt != nil {
		return domain.BodyFormData, "", nil
	}
	if mt, ok := rb.Content.Get("application/xml"); ok && mt != nil {
		return domain.BodyXML, "", nil
	}
	if mt, ok := rb.Content.Get("text/plain"); ok && mt != nil {
		return domain.BodyRaw, "", nil
	}

	return domain.BodyNone, "", nil
}

// FetchSpecFromURL downloads an OpenAPI JSON/YAML file from a URL and parses it.
func FetchSpecFromURL(ctx context.Context, specURL string) (domain.Collection, []domain.Folder, []domain.Request, *domain.Environment, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, specURL, nil)
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return domain.Collection{}, nil, nil, nil, fmt.Errorf("fetch spec returned HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10*1024*1024))
	if err != nil {
		return domain.Collection{}, nil, nil, nil, err
	}

	return ParseSpec(raw, specURL)
}

// ExportCollectionOpenAPI31YAML is ExportCollectionOpenAPI31 rendered as YAML.
func ExportCollectionOpenAPI31YAML(col domain.Collection, requests []domain.Request) (string, error) {
	js, err := ExportCollectionOpenAPI31(col, requests)
	if err != nil {
		return "", err
	}

	var generic any
	if err := yaml.Unmarshal([]byte(js), &generic); err != nil {
		return "", err
	}

	out, err := yaml.Marshal(generic)
	return string(out), err
}

func extractSampleJSON(mt *v3.MediaType) string {
	if mt.Example != nil {
		var decoded any
		if err := mt.Example.Decode(&decoded); err == nil && decoded != nil {
			if b, err := json.MarshalIndent(decoded, "", "  "); err == nil && len(b) > 2 {
				return string(b)
			}
		} else if mt.Example.Value != "" {
			if b, err := json.MarshalIndent(mt.Example.Value, "", "  "); err == nil && len(b) > 2 {
				return string(b)
			}
		}
	}

	if mt.Schema != nil {
		s := mt.Schema.Schema()
		if s != nil && s.Properties != nil {
			sample := make(map[string]any)
			for p := s.Properties.First(); p != nil; p = p.Next() {
				sample[p.Key()] = inferSampleFieldValue(p.Value())
			}

			if b, err := json.MarshalIndent(sample, "", "  "); err == nil {
				return string(b)
			}
		}
	}

	return "{\n  \n}"
}

func inferSampleFieldValue(sp *base.SchemaProxy) any {
	if sp == nil {
		return ""
	}

	sc := sp.Schema()
	if sc == nil || len(sc.Type) == 0 {
		return ""
	}

	switch sc.Type[0] {
	case "integer", "number":
		return 0
	case "boolean":
		return true
	case "array":
		return []any{}
	case "object":
		return map[string]any{}
	default:
		return ""
	}
}

// authForOperation maps the operation's (or the document's) first security requirement onto TAPA
// auth, leaving the credential empty for the user to fill. An explicit empty list means "no auth".
func authForOperation(model *v3.Document, op *v3.Operation) domain.AuthConfig {
	requirements := op.Security
	if requirements == nil {
		requirements = model.Security
	}

	if requirements != nil && len(requirements) == 0 {
		return domain.AuthConfig{Type: domain.AuthNone}
	}

	if model.Components == nil || model.Components.SecuritySchemes == nil {
		return domain.AuthConfig{Type: domain.AuthInherit}
	}

	for _, requirement := range requirements {
		if requirement == nil || requirement.Requirements == nil {
			continue
		}

		for pair := requirement.Requirements.First(); pair != nil; pair = pair.Next() {
			scheme, ok := model.Components.SecuritySchemes.Get(pair.Key())
			if !ok || scheme == nil {
				continue
			}

			if auth, mapped := mapSecurityScheme(scheme); mapped {
				return auth
			}
		}
	}

	return domain.AuthConfig{Type: domain.AuthInherit}
}

func mapSecurityScheme(scheme *v3.SecurityScheme) (domain.AuthConfig, bool) {
	switch strings.ToLower(scheme.Type) {
	case "http":
		switch strings.ToLower(scheme.Scheme) {
		case "bearer":
			return domain.AuthConfig{Type: domain.AuthBearer}, true
		case "basic":
			return domain.AuthConfig{Type: domain.AuthBasic}, true
		case "digest":
			return domain.AuthConfig{Type: domain.AuthDigest}, true
		}

	case "apikey":
		in := strings.ToLower(scheme.In)
		if in != "query" {
			in = "header"
		}

		return domain.AuthConfig{Type: domain.AuthAPIKey, APIKeyName: scheme.Name, APIKeyIn: in}, true

	case "oauth2", "openidconnect":
		return domain.AuthConfig{Type: domain.AuthOAuth2}, true
	}

	return domain.AuthConfig{}, false
}
