package openapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	pbyaml "github.com/pb33f/go-yaml"
	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/orderedmap"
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

	queryParams, pathParams, headers, cookies := mergeSpecParams(item.Parameters, op.Parameters)
	body := extractSpecBody(op.RequestBody)
	headers = append(headers, body.headers...)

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
		Cookies:         cookies,
		Auth:            authForOperation(model, op),
		BodyFormat:      body.format,
		Body:            body.text,
		FormData:        body.form,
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

func mergeSpecParams(pathLevel, opLevel []*v3.Parameter) (query, path, headers, cookies []domain.KeyValue) {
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

	for _, p := range merged {
		values, enabled := paramValues(p)
		rows := paramRows(p, values, enabled)

		switch strings.ToLower(p.In) {
		case "query":
			query = append(query, rows...)
		case "path":
			for i := range rows[:1] {
				rows[i].Enabled = true
			}

			path = append(path, rows[:1]...)
		case "header":
			headers = append(headers, rows[:1]...)
		case "cookie":
			cookies = append(cookies, rows[:1]...)
		}
	}

	return query, path, headers, cookies
}

// paramRows is the rows a parameter makes: one, or one for each value of an array in a query. The
// parameter is switched on when it is required or the document gives it an example.
func paramRows(p *v3.Parameter, values []string, enabled bool) []domain.KeyValue {
	on := enabled || (p.Required != nil && *p.Required)

	if len(values) == 0 {
		values = []string{""}
	}

	rows := make([]domain.KeyValue, 0, len(values))
	for _, value := range values {
		rows = append(rows, domain.KeyValue{
			ID:          domain.NewID("kv-"),
			Key:         p.Name,
			Value:       value,
			Enabled:     on,
			Description: p.Description,
		})
	}

	return rows
}

// paramValues is what a parameter would hold in a request: its example, else a schema example, else
// a default or the first allowed value. Only an example switches the parameter on, since a default
// is what the server does anyway.
func paramValues(p *v3.Parameter) (values []string, fromExample bool) {
	if values = scalarValues(p.Example); len(values) > 0 {
		return values, true
	}

	var schema *base.Schema
	if p.Schema != nil {
		schema = p.Schema.Schema()
	}

	if schema == nil {
		return nil, false
	}

	if values = scalarValues(schema.Example); len(values) > 0 {
		return values, true
	}

	if values = scalarValues(schema.Default); len(values) > 0 {
		return values, false
	}

	if len(schema.Enum) > 0 {
		return scalarValues(schema.Enum[0]), false
	}

	return nil, false
}

// scalarValues reads a YAML example as text: a scalar is one value, a list is one for each entry.
func scalarValues(node *pbyaml.Node) []string {
	if node == nil {
		return nil
	}

	var decoded any
	if err := node.Decode(&decoded); err != nil {
		return nil
	}

	if list, ok := decoded.([]any); ok {
		values := make([]string, 0, len(list))
		for _, item := range list {
			values = append(values, exampleText(item))
		}

		return values
	}

	if decoded == nil {
		return nil
	}

	return []string{exampleText(decoded)}
}

// exampleText writes an example value the way it would be typed into a field.
func exampleText(v any) string {
	switch value := v.(type) {
	case nil:
		return ""
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case int:
		return strconv.Itoa(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	default:
		raw, err := json.Marshal(value)
		if err != nil {
			return ""
		}

		return string(raw)
	}
}

// specBody is what an operation's request body becomes in TAPA: the format, the text of a raw body,
// the fields of a form, and the headers the format needs.
type specBody struct {
	format  domain.BodyFormat
	text    string
	form    []domain.MultipartField
	headers []domain.KeyValue
}

func extractSpecBody(rb *v3.RequestBody) specBody {
	if rb == nil || rb.Content == nil {
		return specBody{format: domain.BodyNone}
	}

	if name, mt := mediaTypeMatching(rb.Content, isJSONMediaType); mt != nil {
		return specBody{
			format:  domain.BodyJSON,
			text:    extractSampleJSON(mt),
			headers: []domain.KeyValue{{ID: domain.NewID("hd-"), Key: "Content-Type", Value: name, Enabled: true}},
		}
	}

	if mt, ok := rb.Content.Get("application/x-www-form-urlencoded"); ok && mt != nil {
		return specBody{format: domain.BodyURLEncoded, form: formFields(mt, false)}
	}

	if mt, ok := rb.Content.Get("multipart/form-data"); ok && mt != nil {
		return specBody{format: domain.BodyFormData, form: formFields(mt, true)}
	}

	if _, mt := mediaTypeMatching(rb.Content, isXMLMediaType); mt != nil {
		return specBody{format: domain.BodyXML, text: exampleBodyText(mt)}
	}

	if mt, ok := rb.Content.Get("text/plain"); ok && mt != nil {
		return specBody{format: domain.BodyRaw, text: exampleBodyText(mt)}
	}

	return specBody{format: domain.BodyNone}
}

// mediaTypeMatching finds the media type of a request body that accept approves, preferring the
// plain application/json or application/xml over a vendor type.
func mediaTypeMatching(content *orderedmap.Map[string, *v3.MediaType], accept func(string) bool) (string, *v3.MediaType) {
	for _, plain := range []string{"application/json", "application/xml"} {
		if mt, ok := content.Get(plain); ok && mt != nil && accept(plain) {
			return plain, mt
		}
	}

	for pair := content.First(); pair != nil; pair = pair.Next() {
		if pair.Value() != nil && accept(pair.Key()) {
			return pair.Key(), pair.Value()
		}
	}

	return "", nil
}

// isJSONMediaType is true for application/json and its relatives: application/vnd.api+json,
// application/problem+json and so on.
func isJSONMediaType(name string) bool {
	base, _, _ := strings.Cut(strings.ToLower(name), ";")

	return base == "application/json" || strings.HasSuffix(base, "+json")
}

func isXMLMediaType(name string) bool {
	base, _, _ := strings.Cut(strings.ToLower(name), ";")

	return base == "application/xml" || base == "text/xml" || strings.HasSuffix(base, "+xml")
}

// exampleBodyText is the text of a non-JSON body's example, when the document gives one.
func exampleBodyText(mt *v3.MediaType) string {
	if values := scalarValues(mt.Example); len(values) == 1 {
		return values[0]
	}

	return ""
}

// formFields reads the fields of a form body: those the schema lists, with the value the example
// gives each. In a multipart body a binary field is a file field, and an encoding says its type.
func formFields(mt *v3.MediaType, multipart bool) []domain.MultipartField {
	example := map[string]any{}
	if mt.Example != nil {
		var decoded map[string]any
		if err := mt.Example.Decode(&decoded); err == nil {
			example = decoded
		}
	}

	var fields []domain.MultipartField

	add := func(key, value string, file bool) {
		field := domain.MultipartField{ID: domain.NewID("fd-"), Key: key, Value: value, FieldType: "text", Enabled: true}
		if file {
			field.FieldType, field.Value = "file", ""
		}

		if multipart && mt.Encoding != nil {
			if encoding, ok := mt.Encoding.Get(key); ok && encoding != nil {
				field.ContentType = encoding.ContentType
			}
		}

		fields = append(fields, field)
	}

	seen := map[string]bool{}

	if mt.Schema != nil {
		if schema := mt.Schema.Schema(); schema != nil && schema.Properties != nil {
			for pair := schema.Properties.First(); pair != nil; pair = pair.Next() {
				key := pair.Key()
				seen[key] = true
				file := multipart && isBinarySchema(pair.Value())

				values := formValues(example[key], pair.Value())
				if len(values) == 0 {
					values = []string{""}
				}

				for _, value := range values {
					add(key, value, file)
				}
			}
		}
	}

	// An example can name fields the schema does not list.
	keys := make([]string, 0, len(example))
	for key := range example {
		if !seen[key] {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	for _, key := range keys {
		for _, value := range formValues(example[key], nil) {
			add(key, value, false)
		}
	}

	return fields
}

// formValues is the value or values of a form field: the example's, else the schema's.
func formValues(example any, sp *base.SchemaProxy) []string {
	switch value := example.(type) {
	case nil:
	case []any:
		values := make([]string, 0, len(value))
		for _, item := range value {
			values = append(values, exampleText(item))
		}

		return values
	default:
		return []string{exampleText(value)}
	}

	if sp == nil {
		return nil
	}

	schema := sp.Schema()
	if schema == nil {
		return nil
	}

	if values := scalarValues(schema.Example); len(values) > 0 {
		return values
	}

	return scalarValues(schema.Default)
}

// isBinarySchema is true for a field that carries a file: a string of format binary.
func isBinarySchema(sp *base.SchemaProxy) bool {
	if sp == nil {
		return false
	}

	schema := sp.Schema()

	return schema != nil && (schema.Format == "binary" || schema.ContentEncoding == "base64")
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
