package importers

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type insPair struct {
	Name     string `json:"name"`
	Value    pmText `json:"value"`
	Type     string `json:"type"`
	FileName string `json:"fileName"`
	Disabled bool   `json:"disabled"`
}

type insAuth struct {
	Type     string `json:"type"`
	Disabled bool   `json:"disabled"`
	Token    pmText `json:"token"`
	Prefix   pmText `json:"prefix"`
	Username pmText `json:"username"`
	Password pmText `json:"password"`
	Key      pmText `json:"key"`
	Value    pmText `json:"value"`
	AddTo    string `json:"addTo"`
}

type insResource struct {
	ID          string          `json:"_id"`
	Type        string          `json:"_type"`
	ParentID    string          `json:"parentId"`
	Name        string          `json:"name"`
	Description pmText          `json:"description"`
	Method      string          `json:"method"`
	URL         string          `json:"url"`
	MetaSortKey float64         `json:"metaSortKey"`
	Headers     []insPair       `json:"headers"`
	Parameters  []insPair       `json:"parameters"`
	Auth        insAuth         `json:"authentication"`
	Data        json.RawMessage `json:"data"`
	Body        struct {
		MimeType string    `json:"mimeType"`
		Text     pmText    `json:"text"`
		Params   []insPair `json:"params"`
	} `json:"body"`
}

// convertInsomniaAuth maps Insomnia's authentication block; an empty or unsupported block inherits.
func convertInsomniaAuth(a insAuth) domain.AuthConfig {
	if a.Disabled {
		return domain.AuthConfig{Type: domain.AuthInherit}
	}

	switch strings.ToLower(a.Type) {
	case "bearer":
		return domain.AuthConfig{Type: domain.AuthBearer, BearerToken: string(a.Token)}

	case "basic":
		return domain.AuthConfig{Type: domain.AuthBasic, BasicUsername: string(a.Username), BasicPassword: string(a.Password)}

	case "apikey":
		in := "header"
		if strings.EqualFold(a.AddTo, "queryParams") {
			in = "query"
		}

		return domain.AuthConfig{Type: domain.AuthAPIKey, APIKeyName: string(a.Key), APIKeyValue: string(a.Value), APIKeyIn: in}

	case "digest":
		return domain.AuthConfig{Type: domain.AuthDigest, DigestUsername: string(a.Username), DigestPassword: string(a.Password)}

	case "none":
		return domain.AuthConfig{Type: domain.AuthNone}
	}

	return domain.AuthConfig{Type: domain.AuthInherit}
}

// flattenEnvironment turns an Insomnia environment "data" object into variables. Nested objects
// are skipped (TAPA variables are flat); numbers and booleans are stringified.
func flattenEnvironment(raw json.RawMessage) []domain.KeyValue {
	var data map[string]any
	if json.Unmarshal(raw, &data) != nil {
		return nil
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var vars []domain.KeyValue

	for _, k := range keys {
		var value string

		switch v := data[k].(type) {
		case string:
			value = v
		case float64:
			value = strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			value = strconv.FormatBool(v)
		default:
			continue
		}

		vars = append(vars, domain.KeyValue{ID: domain.NewID("cv-"), Key: k, Value: value, Enabled: true})
	}

	return vars
}

// ParseInsomniaV4 imports an Insomnia v4 JSON export into a Collection, Folders and Requests.
// Auth, form/multipart/GraphQL bodies, request ordering and the workspace's base environment
// (imported as collection variables) are preserved.
func ParseInsomniaV4(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error) {
	var doc struct {
		Resources []insResource `json:"resources"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return domain.Collection{}, nil, nil, fmt.Errorf("invalid Insomnia v4 JSON: %w", err)
	}

	now := time.Now().UTC()
	colID := domain.NewID("col-")
	col := domain.Collection{ID: colID, Name: "Imported Insomnia Workspace", UpdatedAt: now}

	// Insomnia stores siblings in arbitrary order and sorts by metaSortKey.
	resources := doc.Resources
	sort.SliceStable(resources, func(i, j int) bool { return resources[i].MetaSortKey < resources[j].MetaSortKey })

	workspaceID := ""
	folderIDs := make(map[string]string)

	for _, r := range resources {
		switch r.Type {
		case "workspace":
			workspaceID = r.ID
			if r.Name != "" {
				col.Name = r.Name
			}

			col.Description = string(r.Description)

		case "request_group":
			folderIDs[r.ID] = domain.NewID("fld-")
		}
	}

	var (
		folders  []domain.Folder
		requests []domain.Request
	)

	for _, r := range resources {
		switch r.Type {
		case "request_group":
			folders = append(folders, domain.Folder{
				ID:           folderIDs[r.ID],
				CollectionID: colID,
				ParentID:     folderIDs[r.ParentID],
				Name:         r.Name,
				SharedAuth:   convertInsomniaAuth(r.Auth),
				Position:     len(folders),
				UpdatedAt:    now,
			})

		case "environment":
			// Only the workspace's base environment maps cleanly onto collection variables.
			if r.ParentID == workspaceID && len(col.Variables) == 0 {
				col.Variables = flattenEnvironment(r.Data)
			}

		case "request":
			requests = append(requests, convertInsomniaRequest(r, colID, folderIDs[r.ParentID], len(requests), now))
		}
	}

	return col, folders, requests, nil
}

func convertInsomniaRequest(r insResource, colID, folderID string, position int, now time.Time) domain.Request {
	req := domain.Request{
		ID:              domain.NewID("req-"),
		CollectionID:    colID,
		FolderID:        folderID,
		Name:            r.Name,
		Description:     string(r.Description),
		Method:          domain.HTTPMethod(strings.ToUpper(firstNonEmpty(r.Method, "GET"))),
		URL:             r.URL,
		Auth:            convertInsomniaAuth(r.Auth),
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		Position:        position,
		UpdatedAt:       now,
	}

	for _, h := range r.Headers {
		req.Headers = append(req.Headers, domain.KeyValue{ID: domain.NewID("hd-"), Key: h.Name, Value: string(h.Value), Enabled: !h.Disabled})
	}

	for _, p := range r.Parameters {
		req.QueryParams = append(req.QueryParams, domain.KeyValue{ID: domain.NewID("qp-"), Key: p.Name, Value: string(p.Value), Enabled: !p.Disabled})
	}

	applyInsomniaBody(&req, r)

	return req
}

func applyInsomniaBody(req *domain.Request, r insResource) {
	mime := strings.ToLower(r.Body.MimeType)
	text := string(r.Body.Text)

	switch {
	case strings.Contains(mime, "x-www-form-urlencoded"), strings.Contains(mime, "multipart/form-data"):
		req.BodyFormat = domain.BodyURLEncoded
		if strings.Contains(mime, "multipart") {
			req.BodyFormat = domain.BodyFormData
		}

		for _, p := range r.Body.Params {
			field := domain.MultipartField{ID: domain.NewID("fd-"), Key: p.Name, Value: string(p.Value), FieldType: "text", Enabled: !p.Disabled}
			if p.Type == "file" {
				field.FieldType, field.FilePath, field.Value = "file", p.FileName, ""
			}

			req.FormData = append(req.FormData, field)
		}

	case strings.Contains(mime, "graphql"):
		req.BodyFormat = domain.BodyGraphQL

		var gql struct {
			Query     string `json:"query"`
			Variables any    `json:"variables"`
		}

		if json.Unmarshal([]byte(text), &gql) == nil {
			req.GraphQL.Query = gql.Query

			if gql.Variables != nil {
				if vars, err := json.MarshalIndent(gql.Variables, "", "  "); err == nil {
					req.GraphQL.Variables = string(vars)
				}
			}
		} else {
			req.GraphQL.Query = text
		}

	case text == "":
		req.BodyFormat = domain.BodyNone

	case strings.Contains(mime, "xml"):
		req.BodyFormat, req.Body = domain.BodyXML, text

	case strings.Contains(mime, "json"):
		req.BodyFormat, req.Body = domain.BodyJSON, text

	default:
		req.BodyFormat, req.Body = domain.BodyRaw, text
	}
}
