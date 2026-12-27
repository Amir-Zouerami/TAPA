package importers

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// TapaArchive is the portable JSON interchange format for .tapa workspace backups.
type TapaArchive = domain.TapaArchive

// ParseBruno converts a Bruno (.bru) request file into a domain.Request.
func ParseBruno(raw string, name string) (domain.Request, error) {
	req := domain.Request{
		ID:              domain.NewID("req-"),
		Name:            strings.TrimSuffix(name, ".bru"),
		Method:          domain.MethodGET,
		BodyFormat:      domain.BodyNone,
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		UpdatedAt:       time.Now().UTC(),
	}

	if req.Name == "" {
		req.Name = "Imported Bruno Request"
	}

	section := ""
	braceDepth := 0
	var bodyLines []string

	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if section == "" && strings.HasSuffix(trimmed, "{") {
			secName := strings.TrimSpace(strings.TrimSuffix(trimmed, "{"))
			section = strings.ToLower(secName)
			braceDepth = 1
			switch section {
			case "get", "post", "put", "patch", "delete", "options", "head":
				req.Method = domain.HTTPMethod(strings.ToUpper(section))
			case "body:json":
				req.BodyFormat = domain.BodyJSON
			case "body:xml":
				req.BodyFormat = domain.BodyXML
			case "body:text":
				req.BodyFormat = domain.BodyRaw
			}

			continue
		}

		if section != "" {
			opens := strings.Count(trimmed, "{")
			closes := strings.Count(trimmed, "}")
			if braceDepth+opens-closes <= 0 {
				section = ""
				braceDepth = 0
				continue
			}

			braceDepth += opens - closes
		}

		switch section {
		case "meta":
			if k, v, ok := strings.Cut(trimmed, ":"); ok && strings.TrimSpace(k) == "name" {
				req.Name = strings.TrimSpace(v)
			}
		case "get", "post", "put", "patch", "delete", "options", "head":
			if k, v, ok := strings.Cut(trimmed, ":"); ok && strings.TrimSpace(k) == "url" {
				req.URL = strings.TrimSpace(v)
			}
		case "headers":
			if k, v, ok := strings.Cut(trimmed, ":"); ok {
				key := strings.TrimSpace(k)
				enabled := !strings.HasPrefix(key, "~")
				key = strings.TrimPrefix(key, "~")
				req.Headers = append(req.Headers, domain.KeyValue{
					ID:      domain.NewID("hd-"),
					Key:     key,
					Value:   strings.TrimSpace(v),
					Enabled: enabled,
				})
			}
		case "body:json", "body:xml", "body:text":
			bodyLines = append(bodyLines, line)
		}
	}

	if len(bodyLines) > 0 {
		req.Body = strings.TrimSpace(strings.Join(bodyLines, "\n"))
	}

	if req.URL == "" {
		return req, fmt.Errorf("no URL found in .bru file")
	}

	return req, nil
}

// ParseHAR imports an HTTP Archive (HAR 1.2) file into a Collection and Requests.
func ParseHAR(raw []byte) (domain.Collection, []domain.Request, error) {
	type harKV struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	}

	type harPostData struct {
		MimeType string `json:"mimeType"`
		Text     string `json:"text"`
	}

	type harReq struct {
		Method   string      `json:"method"`
		URL      string      `json:"url"`
		Headers  []harKV     `json:"headers"`
		PostData harPostData `json:"postData"`
	}

	type harEntry struct {
		Request harReq `json:"request"`
	}

	type harDoc struct {
		Log struct {
			Entries []harEntry `json:"entries"`
		} `json:"log"`
	}

	var doc harDoc
	if err := json.Unmarshal(raw, &doc); err != nil {
		return domain.Collection{}, nil, fmt.Errorf("invalid HAR JSON: %w", err)
	}

	now := time.Now().UTC()
	colID := domain.NewID("col-")
	col := domain.Collection{
		ID:          colID,
		Name:        "Imported HAR Trace",
		Description: fmt.Sprintf("Imported %d recorded HTTP entries", len(doc.Log.Entries)),
		UpdatedAt:   now,
	}

	reqs := make([]domain.Request, 0, len(doc.Log.Entries))
	for i, e := range doc.Log.Entries {
		headers := make([]domain.KeyValue, 0, len(e.Request.Headers))
		for _, h := range e.Request.Headers {
			lower := strings.ToLower(h.Name)
			if strings.HasPrefix(h.Name, ":") || lower == "content-length" || lower == "connection" || lower == "host" {
				continue
			}

			headers = append(headers, domain.KeyValue{
				ID:      domain.NewID("hd-"),
				Key:     h.Name,
				Value:   h.Value,
				Enabled: true,
			})
		}

		fmtType := domain.BodyNone
		if e.Request.PostData.Text != "" {
			if strings.Contains(strings.ToLower(e.Request.PostData.MimeType), "json") {
				fmtType = domain.BodyJSON
			} else {
				fmtType = domain.BodyRaw
			}
		}

		reqs = append(reqs, domain.Request{
			ID:              domain.NewID("req-"),
			CollectionID:    colID,
			Name:            fmt.Sprintf("%s %s", strings.ToUpper(e.Request.Method), e.Request.URL),
			Method:          domain.HTTPMethod(strings.ToUpper(e.Request.Method)),
			URL:             e.Request.URL,
			Headers:         headers,
			Auth:            domain.AuthConfig{Type: domain.AuthNone},
			BodyFormat:      fmtType,
			Body:            e.Request.PostData.Text,
			TimeoutMs:       30000,
			FollowRedirects: true,
			MaxRedirects:    10,
			VerifySSL:       true,
			AutoEncodeURL:   true,
			Position:        i,
			UpdatedAt:       now,
		})
	}

	return col, reqs, nil
}

// ExportTapaArchive serializes workspace entities into a portable .tapa JSON archive (secrets redacted).
func ExportTapaArchive(cols []domain.Collection, folders []domain.Folder, reqs []domain.Request, envs []domain.Environment, examples []domain.RequestExample) (string, error) {
	cleanCols := make([]domain.Collection, len(cols))
	for i, c := range cols {
		cleanCols[i] = redact.ScrubCollection(c)
	}

	cleanFolders := make([]domain.Folder, len(folders))
	for i, f := range folders {
		cleanFolders[i] = redact.ScrubFolder(f)
	}

	cleanReqs := make([]domain.Request, len(reqs))
	for i, r := range reqs {
		cleanReqs[i] = redact.ScrubRequestSecrets(r)
	}

	cleanEnvs := make([]domain.Environment, len(envs))
	for i, e := range envs {
		e.Variables = redact.ScrubVariables(e.Variables)
		cleanEnvs[i] = e
	}

	cleanExamples := make([]domain.RequestExample, len(examples))
	for i, ex := range examples {
		cleanExamples[i] = redact.ScrubExample(ex)
	}

	b, err := json.MarshalIndent(TapaArchive{
		Version:      "1.0",
		ExportedAt:   time.Now().UTC(),
		Collections:  cleanCols,
		Folders:      cleanFolders,
		Requests:     cleanReqs,
		Environments: cleanEnvs,
		Examples:     cleanExamples,
	}, "", "  ")
	return string(b), err
}

// ParseTapaArchive parses a .tapa JSON archive.
func ParseTapaArchive(raw []byte) (TapaArchive, error) {
	var arc TapaArchive
	if err := json.Unmarshal(raw, &arc); err != nil {
		return TapaArchive{}, fmt.Errorf("invalid .tapa archive: %w", err)
	}

	return arc, nil
}

// ExportPostmanV21 serializes a collection, its folders and requests as a Postman Collection v2.1 JSON
// document. Credentials and sensitive headers are redacted, matching the other export formats.
func ExportPostmanV21(col domain.Collection, folders []domain.Folder, reqs []domain.Request) (string, error) {
	children := make(map[string][]domain.Folder)
	for _, f := range folders {
		if f.CollectionID == col.ID {
			children[f.ParentID] = append(children[f.ParentID], f)
		}
	}

	items := buildPostmanItems(col.ID, "", 0, children, reqs)
	for _, r := range reqs {
		if r.CollectionID == col.ID && r.FolderID == "" {
			items = append(items, buildPostmanRequestItem(r))
		}
	}

	doc := map[string]any{
		"info": map[string]any{
			"name":        col.Name,
			"description": col.Description,
			"schema":      "https://schema.getpostman.com/json/collection/v2.1.0/collection.json",
		},
		"item": items,
	}

	if a := toPostmanAuth(col.SharedAuth); a != nil {
		doc["auth"] = a
	}

	if vars := redact.ScrubVariables(col.Variables); len(vars) > 0 {
		pv := make([]map[string]any, 0, len(vars))
		for _, v := range vars {
			pv = append(pv, map[string]any{"key": v.Key, "value": v.Value, "disabled": !v.Enabled})
		}
		doc["variable"] = pv
	}

	b, err := json.MarshalIndent(doc, "", "  ")
	return string(b), err
}

type pmExportKV struct {
	Key      string `json:"key"`
	Value    string `json:"value"`
	Disabled bool   `json:"disabled,omitempty"`
	Type     string `json:"type,omitempty"`
	Src      string `json:"src,omitempty"`
}

type pmExportBody struct {
	Mode       string       `json:"mode"`
	Raw        string       `json:"raw,omitempty"`
	URLEncoded []pmExportKV `json:"urlencoded,omitempty"`
	FormData   []pmExportKV `json:"formdata,omitempty"`
	GraphQL    *struct {
		Query     string `json:"query"`
		Variables string `json:"variables"`
	} `json:"graphql,omitempty"`
	Options *struct {
		Raw struct {
			Language string `json:"language"`
		} `json:"raw"`
	} `json:"options,omitempty"`
}

type pmExportAuthAttr struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

type pmExportAuth struct {
	Type   string             `json:"type"`
	Bearer []pmExportAuthAttr `json:"bearer,omitempty"`
	Basic  []pmExportAuthAttr `json:"basic,omitempty"`
	APIKey []pmExportAuthAttr `json:"apikey,omitempty"`
}

// pmExportURL is a Postman URL object: the text, and the query and path variables behind it, so a
// disabled query row or a path value survives the trip.
type pmExportURL struct {
	Raw      string       `json:"raw"`
	Query    []pmExportKV `json:"query,omitempty"`
	Variable []pmExportKV `json:"variable,omitempty"`
}

type pmExportRequest struct {
	Method      string        `json:"method"`
	Header      []pmExportKV  `json:"header"`
	URL         pmExportURL   `json:"url"`
	Body        *pmExportBody `json:"body,omitempty"`
	Auth        *pmExportAuth `json:"auth,omitempty"`
	Description string        `json:"description,omitempty"`
}

type pmExportScript struct {
	Type string   `json:"type"`
	Exec []string `json:"exec"`
}

type pmExportEvent struct {
	Listen string         `json:"listen"`
	Script pmExportScript `json:"script"`
}

type pmExportItem struct {
	Name    string           `json:"name"`
	Event   []pmExportEvent  `json:"event,omitempty"`
	Request *pmExportRequest `json:"request,omitempty"`
	Item    []pmExportItem   `json:"item,omitempty"`
	Auth    *pmExportAuth    `json:"auth,omitempty"`
}

func toPostmanEvents(pre, test string) []pmExportEvent {
	var out []pmExportEvent
	if norm := strings.ReplaceAll(pre, "\r\n", "\n"); strings.TrimSpace(norm) != "" {
		out = append(out, pmExportEvent{Listen: "prerequest", Script: pmExportScript{Type: "text/javascript", Exec: strings.Split(norm, "\n")}})
	}
	if norm := strings.ReplaceAll(test, "\r\n", "\n"); strings.TrimSpace(norm) != "" {
		out = append(out, pmExportEvent{Listen: "test", Script: pmExportScript{Type: "text/javascript", Exec: strings.Split(norm, "\n")}})
	}
	return out
}

func toPostmanAuth(a domain.AuthConfig) *pmExportAuth {
	a = redact.ScrubAuthConfig(a)
	switch a.Type {
	case domain.AuthBearer:
		return &pmExportAuth{Type: "bearer", Bearer: []pmExportAuthAttr{{Key: "token", Value: redact.Placeholder, Type: "string"}}}
	case domain.AuthBasic:
		return &pmExportAuth{Type: "basic", Basic: []pmExportAuthAttr{
			{Key: "username", Value: a.BasicUsername, Type: "string"},
			{Key: "password", Value: redact.Placeholder, Type: "string"},
		}}
	case domain.AuthAPIKey:
		in := a.APIKeyIn
		if in == "" {
			in = "header"
		}
		return &pmExportAuth{Type: "apikey", APIKey: []pmExportAuthAttr{
			{Key: "key", Value: a.APIKeyName, Type: "string"},
			{Key: "value", Value: redact.Placeholder, Type: "string"},
			{Key: "in", Value: in, Type: "string"},
		}}
	case domain.AuthNone:
		return &pmExportAuth{Type: "noauth"}
	default:
		return nil
	}
}

func toPostmanKVs(in []domain.KeyValue) []pmExportKV {
	out := make([]pmExportKV, 0, len(in))
	for _, k := range in {
		out = append(out, pmExportKV{Key: k.Key, Value: k.Value, Disabled: !k.Enabled})
	}
	return out
}

func buildPostmanBody(r domain.Request) *pmExportBody {
	switch r.BodyFormat {
	case domain.BodyJSON, domain.BodyXML, domain.BodyRaw:
		b := &pmExportBody{Mode: "raw", Raw: r.Body}
		lang := "text"
		if r.BodyFormat == domain.BodyJSON {
			lang = "json"
		} else if r.BodyFormat == domain.BodyXML {
			lang = "xml"
		}
		b.Options = &struct {
			Raw struct {
				Language string `json:"language"`
			} `json:"raw"`
		}{}
		b.Options.Raw.Language = lang
		return b
	case domain.BodyURLEncoded:
		b := &pmExportBody{Mode: "urlencoded"}
		for _, f := range r.FormData {
			b.URLEncoded = append(b.URLEncoded, pmExportKV{Key: f.Key, Value: f.Value, Disabled: !f.Enabled})
		}
		return b
	case domain.BodyFormData:
		b := &pmExportBody{Mode: "formdata"}
		for _, f := range r.FormData {
			e := pmExportKV{Key: f.Key, Value: f.Value, Disabled: !f.Enabled, Type: "text"}
			if f.FieldType == "file" {
				e.Type, e.Src, e.Value = "file", f.FilePath, ""
			}
			b.FormData = append(b.FormData, e)
		}
		return b
	case domain.BodyGraphQL:
		b := &pmExportBody{Mode: "graphql"}
		b.GraphQL = &struct {
			Query     string `json:"query"`
			Variables string `json:"variables"`
		}{Query: r.GraphQL.Query, Variables: r.GraphQL.Variables}
		return b
	default:
		return nil
	}
}

// postmanURL writes a request's address as Postman does. Query rows win over the address's own
// parameters of the same name, as when TAPA sends the request, and a disabled row stays in `query`
// flagged, out of the text.
func postmanURL(r domain.Request) pmExportURL {
	base, rawQuery, _ := strings.Cut(r.URL, "?")

	managed := make(map[string]bool, len(r.QueryParams))
	for _, row := range r.QueryParams {
		if key := strings.TrimSpace(row.Key); key != "" {
			managed[key] = true
		}
	}

	var parts []string

	var query []pmExportKV

	for _, seg := range strings.Split(rawQuery, "&") {
		if seg == "" {
			continue
		}

		rawKey, rawValue, _ := strings.Cut(seg, "=")
		key, kerr := url.QueryUnescape(rawKey)
		value, verr := url.QueryUnescape(rawValue)

		if kerr != nil || verr != nil {
			key, value = rawKey, rawValue
		}

		if managed[key] || managed[rawKey] {
			continue
		}

		parts = append(parts, seg)
		query = append(query, pmExportKV{Key: key, Value: value})
	}

	for _, row := range r.QueryParams {
		if strings.TrimSpace(row.Key) == "" {
			continue
		}

		query = append(query, pmExportKV{Key: row.Key, Value: row.Value, Disabled: !row.Enabled})

		if row.Enabled {
			parts = append(parts, row.Key+"="+row.Value)
		}
	}

	out := pmExportURL{Raw: base, Query: query}
	if len(parts) > 0 {
		out.Raw += "?" + strings.Join(parts, "&")
	}

	for _, row := range r.PathParams {
		if strings.TrimSpace(row.Key) != "" {
			out.Variable = append(out.Variable, pmExportKV{Key: row.Key, Value: row.Value})
		}
	}

	return out
}

func buildPostmanRequestItem(r domain.Request) pmExportItem {
	r = redact.ScrubRequestSecrets(r)
	rq := &pmExportRequest{
		Method:      string(r.Method),
		Header:      toPostmanKVs(r.Headers),
		Body:        buildPostmanBody(r),
		Auth:        toPostmanAuth(r.Auth),
		Description: r.Description,
	}
	rq.URL = postmanURL(r)
	return pmExportItem{Name: r.Name, Event: toPostmanEvents(r.PreRequestScript, r.TestScript), Request: rq}
}

func buildPostmanItems(colID, parent string, depth int, children map[string][]domain.Folder, reqs []domain.Request) []pmExportItem {
	var out []pmExportItem
	if depth > 32 {
		return out
	}

	for _, f := range children[parent] {
		it := pmExportItem{Name: f.Name, Item: buildPostmanItems(colID, f.ID, depth+1, children, reqs), Auth: toPostmanAuth(f.SharedAuth)}
		if it.Item == nil {
			it.Item = []pmExportItem{}
		}
		for _, r := range reqs {
			if r.CollectionID == colID && r.FolderID == f.ID {
				it.Item = append(it.Item, buildPostmanRequestItem(r))
			}
		}
		out = append(out, it)
	}

	return out
}
