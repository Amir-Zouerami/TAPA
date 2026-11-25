package importers

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// pmText accepts every shape the Postman schema allows for free text: a string, an object with a
// "content" field (rich descriptions), an array (multi-file "src"), a number/bool, or null.
type pmText string

func (t *pmText) UnmarshalJSON(data []byte) error {
	var asString string
	if json.Unmarshal(data, &asString) == nil {
		*t = pmText(asString)
		return nil
	}

	var asObject struct {
		Content string `json:"content"`
		Value   string `json:"value"`
	}

	if json.Unmarshal(data, &asObject) == nil && (asObject.Content != "" || asObject.Value != "") {
		*t = pmText(firstNonEmpty(asObject.Content, asObject.Value))
		return nil
	}

	var asArray []pmText
	if json.Unmarshal(data, &asArray) == nil {
		if len(asArray) > 0 {
			*t = asArray[0]
		}

		return nil
	}

	var asNumber json.Number
	if json.Unmarshal(data, &asNumber) == nil {
		*t = pmText(asNumber.String())
		return nil
	}

	var asBool bool
	if json.Unmarshal(data, &asBool) == nil {
		*t = pmText(strconv.FormatBool(asBool))
	}

	// null and anything exotic simply become empty text instead of failing the whole import.
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

type pmKV struct {
	Key      string `json:"key"`
	Value    pmText `json:"value"`
	Type     string `json:"type"`
	Src      pmText `json:"src"`
	Disabled bool   `json:"disabled"`
}

// pmParts reads "host" / "path", which may be a string or an array of strings or {type,value} objects.
type pmParts []string

func (p *pmParts) UnmarshalJSON(data []byte) error {
	var asString string
	if json.Unmarshal(data, &asString) == nil {
		*p = pmParts{asString}
		return nil
	}

	var items []pmText
	if json.Unmarshal(data, &items) == nil {
		for _, item := range items {
			*p = append(*p, string(item))
		}
	}

	return nil
}

type pmURL struct {
	Raw      string
	Protocol string
	Host     pmParts
	Path     pmParts
	Port     string
	Query    []pmKV
	Variable []pmKV
}

func (u *pmURL) UnmarshalJSON(data []byte) error {
	var asString string
	if json.Unmarshal(data, &asString) == nil {
		u.Raw = asString
		return nil
	}

	var obj struct {
		Raw      pmText  `json:"raw"`
		Protocol pmText  `json:"protocol"`
		Host     pmParts `json:"host"`
		Path     pmParts `json:"path"`
		Port     pmText  `json:"port"`
		Query    []pmKV  `json:"query"`
		Variable []pmKV  `json:"variable"`
	}

	if err := json.Unmarshal(data, &obj); err != nil {
		return nil
	}

	*u = pmURL{
		Raw: string(obj.Raw), Protocol: string(obj.Protocol), Host: obj.Host, Path: obj.Path,
		Port: string(obj.Port), Query: obj.Query, Variable: obj.Variable,
	}

	return nil
}

// resolve returns the URL text: "raw" when present, otherwise rebuilt from protocol/host/port/path.
func (u pmURL) resolve() string {
	if u.Raw != "" {
		return u.Raw
	}

	host := strings.Join(u.Host, ".")
	if host == "" {
		return ""
	}

	out := host
	if u.Protocol != "" {
		out = u.Protocol + "://" + out
	}

	if u.Port != "" {
		out += ":" + u.Port
	}

	if len(u.Path) > 0 {
		out += "/" + strings.Join(u.Path, "/")
	}

	return out
}

type pmAuthAttr struct {
	Key   string `json:"key"`
	Value pmText `json:"value"`
}

type pmAuth struct {
	Type   string       `json:"type"`
	Bearer []pmAuthAttr `json:"bearer"`
	Basic  []pmAuthAttr `json:"basic"`
	APIKey []pmAuthAttr `json:"apikey"`
	OAuth2 []pmAuthAttr `json:"oauth2"`
	Digest []pmAuthAttr `json:"digest"`
	AWSV4  []pmAuthAttr `json:"awsv4"`
}

func (a *pmAuth) attrs() []pmAuthAttr {
	switch a.Type {
	case "bearer":
		return a.Bearer
	case "basic":
		return a.Basic
	case "apikey":
		return a.APIKey
	case "oauth2":
		return a.OAuth2
	case "digest":
		return a.Digest
	case "awsv4":
		return a.AWSV4
	}

	return nil
}

// convert maps a Postman auth block; a missing block inherits from the parent.
func (a *pmAuth) convert() domain.AuthConfig {
	if a == nil {
		return domain.AuthConfig{Type: domain.AuthInherit}
	}

	attrs := a.attrs()
	get := func(key string) string {
		for _, attr := range attrs {
			if attr.Key == key {
				return string(attr.Value)
			}
		}

		return ""
	}

	switch a.Type {
	case "bearer":
		return domain.AuthConfig{Type: domain.AuthBearer, BearerToken: get("token")}

	case "basic":
		return domain.AuthConfig{Type: domain.AuthBasic, BasicUsername: get("username"), BasicPassword: get("password")}

	case "apikey":
		return domain.AuthConfig{
			Type:        domain.AuthAPIKey,
			APIKeyName:  get("key"),
			APIKeyValue: get("value"),
			APIKeyIn:    firstNonEmpty(get("in"), "header"),
		}

	case "oauth2":
		return domain.AuthConfig{
			Type:           domain.AuthOAuth2,
			OAuth2Token:    get("accessToken"),
			OAuth2TokenURL: get("accessTokenUrl"),
			OAuth2ClientID: get("clientId"),
			OAuth2Secret:   get("clientSecret"),
			OAuth2Scope:    get("scope"),
		}

	case "digest":
		return domain.AuthConfig{Type: domain.AuthDigest, DigestUsername: get("username"), DigestPassword: get("password")}

	case "awsv4":
		return domain.AuthConfig{
			Type:            domain.AuthAWSSigV4,
			AWSAccessKey:    get("accessKey"),
			AWSSecretKey:    get("secretKey"),
			AWSSessionToken: get("sessionToken"),
			AWSRegion:       get("region"),
			AWSService:      get("service"),
		}

	case "noauth":
		return domain.AuthConfig{Type: domain.AuthNone}
	}

	return domain.AuthConfig{Type: domain.AuthInherit}
}

type pmBody struct {
	Mode       string `json:"mode"`
	Raw        pmText `json:"raw"`
	URLEncoded []pmKV `json:"urlencoded"`
	FormData   []pmKV `json:"formdata"`
	File       struct {
		Src pmText `json:"src"`
	} `json:"file"`
	GraphQL struct {
		Query     pmText `json:"query"`
		Variables pmText `json:"variables"`
	} `json:"graphql"`
	Options struct {
		Raw struct {
			Language string `json:"language"`
		} `json:"raw"`
	} `json:"options"`
}

type pmRequest struct {
	Auth        *pmAuth `json:"auth"`
	Method      string  `json:"method"`
	Header      []pmKV  `json:"header"`
	URL         pmURL   `json:"url"`
	Body        pmBody  `json:"body"`
	Description pmText  `json:"description"`
}

// UnmarshalJSON accepts the "request is just a URL string" shorthand as a GET.
func (r *pmRequest) UnmarshalJSON(data []byte) error {
	var asString string
	if json.Unmarshal(data, &asString) == nil {
		*r = pmRequest{Method: "GET", URL: pmURL{Raw: asString}}
		return nil
	}

	type plain pmRequest

	var obj plain
	if err := json.Unmarshal(data, &obj); err != nil {
		return err
	}

	*r = pmRequest(obj)

	return nil
}

type pmEvent struct {
	Listen string `json:"listen"`
	Script struct {
		Exec []string `json:"exec"`
	} `json:"script"`
}

func extractPostmanScripts(events []pmEvent) (pre, test string) {
	var preLines, testLines []string
	for _, ev := range events {
		if len(ev.Script.Exec) == 0 {
			continue
		}
		switch ev.Listen {
		case "prerequest":
			preLines = append(preLines, strings.Join(ev.Script.Exec, "\n"))
		case "test":
			testLines = append(testLines, strings.Join(ev.Script.Exec, "\n"))
		}
	}

	return strings.TrimSpace(strings.Join(preLines, "\n")), strings.TrimSpace(strings.Join(testLines, "\n"))
}

func joinScripts(parts ...string) string {
	var kept []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			kept = append(kept, trimmed)
		}
	}

	return strings.Join(kept, "\n\n")
}

type pmItem struct {
	Auth    *pmAuth    `json:"auth"`
	Name    string     `json:"name"`
	Event   []pmEvent  `json:"event"`
	Request *pmRequest `json:"request"`
	Item    []pmItem   `json:"item"`
}

type pmCollection struct {
	Auth     *pmAuth   `json:"auth"`
	Variable []pmKV    `json:"variable"`
	Event    []pmEvent `json:"event"`
	Info     struct {
		Name        string `json:"name"`
		Description pmText `json:"description"`
	} `json:"info"`
	Item []pmItem `json:"item"`
}

// ParsePostmanV21 imports a Postman Collection v2.1 JSON payload into a Collection, Folders and Requests.
// Schema shapes that vary between Postman versions are accepted; features TAPA has no equivalent for
// (collection scripts, folder variables) are ignored rather than failing the import.
func ParsePostmanV21(raw []byte) (domain.Collection, []domain.Folder, []domain.Request, error) {
	var pm pmCollection
	if err := json.Unmarshal(raw, &pm); err != nil {
		return domain.Collection{}, nil, nil, fmt.Errorf("invalid Postman v2.1 JSON: %w", err)
	}

	now := time.Now().UTC()
	colID := domain.NewID("col-")

	col := domain.Collection{
		ID:          colID,
		Name:        firstNonEmpty(pm.Info.Name, "Imported Postman Collection"),
		Description: string(pm.Info.Description),
		UpdatedAt:   now,
	}

	if pm.Auth != nil {
		col.SharedAuth = pm.Auth.convert()
	}

	for _, v := range pm.Variable {
		if v.Key == "" {
			continue
		}

		col.Variables = append(col.Variables, domain.KeyValue{
			ID: domain.NewID("cv-"), Key: v.Key, Value: string(v.Value), Enabled: !v.Disabled,
		})
	}

	colPre, colTest := extractPostmanScripts(pm.Event)
	w := postmanWalker{colID: colID, now: now}
	w.walk(pm.Item, "", colPre, colTest)

	return col, w.folders, w.requests, nil
}

type postmanWalker struct {
	colID    string
	now      time.Time
	folders  []domain.Folder
	requests []domain.Request
}

func (w *postmanWalker) walk(items []pmItem, parentID, inheritedPre, inheritedTest string) {
	for _, it := range items {
		itemPre, itemTest := extractPostmanScripts(it.Event)
		mergedPre := joinScripts(inheritedPre, itemPre)
		mergedTest := joinScripts(inheritedTest, itemTest)

		switch {
		case it.Request == nil && len(it.Item) > 0:
			folder := domain.Folder{
				ID:           domain.NewID("fld-"),
				CollectionID: w.colID,
				ParentID:     parentID,
				Name:         it.Name,
				Position:     len(w.folders),
				UpdatedAt:    w.now,
			}

			if it.Auth != nil {
				folder.SharedAuth = it.Auth.convert()
			}

			w.folders = append(w.folders, folder)
			w.walk(it.Item, folder.ID, mergedPre, mergedTest)

		case it.Request != nil:
			req := w.convertRequest(it, parentID)
			req.PreRequestScript = mergedPre
			req.TestScript = mergedTest
			w.requests = append(w.requests, req)
		}
	}
}

func (w *postmanWalker) convertRequest(it pmItem, folderID string) domain.Request {
	r := it.Request

	req := domain.Request{
		ID:              domain.NewID("req-"),
		CollectionID:    w.colID,
		FolderID:        folderID,
		Name:            it.Name,
		Description:     string(r.Description),
		Method:          domain.HTTPMethod(strings.ToUpper(firstNonEmpty(r.Method, "GET"))),
		URL:             r.URL.resolve(),
		Auth:            r.Auth.convert(),
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		Position:        len(w.requests),
		UpdatedAt:       w.now,
	}

	for _, h := range r.Header {
		req.Headers = append(req.Headers, domain.KeyValue{
			ID: domain.NewID("hd-"), Key: h.Key, Value: string(h.Value), Enabled: !h.Disabled,
		})
	}

	for _, q := range r.URL.Query {
		if q.Key != "" {
			req.QueryParams = append(req.QueryParams, domain.KeyValue{
				ID: domain.NewID("qp-"), Key: q.Key, Value: string(q.Value), Enabled: !q.Disabled,
			})
		}
	}

	for _, v := range r.URL.Variable {
		if v.Key != "" {
			req.PathParams = append(req.PathParams, domain.KeyValue{
				ID: domain.NewID("pp-"), Key: v.Key, Value: string(v.Value), Enabled: true,
			})
		}
	}

	applyPostmanBody(&req, r.Body)

	return req
}

func applyPostmanBody(req *domain.Request, b pmBody) {
	req.BodyFormat = domain.BodyNone

	switch b.Mode {
	case "urlencoded":
		req.BodyFormat = domain.BodyURLEncoded
		for _, kv := range b.URLEncoded {
			req.FormData = append(req.FormData, domain.MultipartField{
				ID: domain.NewID("fd-"), Key: kv.Key, Value: string(kv.Value), FieldType: "text", Enabled: !kv.Disabled,
			})
		}

	case "formdata":
		req.BodyFormat = domain.BodyFormData
		for _, kv := range b.FormData {
			field := domain.MultipartField{
				ID: domain.NewID("fd-"), Key: kv.Key, Value: string(kv.Value), FieldType: "text", Enabled: !kv.Disabled,
			}

			if kv.Type == "file" {
				field.FieldType, field.FilePath, field.Value = "file", string(kv.Src), ""
			}

			req.FormData = append(req.FormData, field)
		}

	case "graphql":
		req.BodyFormat = domain.BodyGraphQL
		req.GraphQL = domain.GraphQLBody{Query: string(b.GraphQL.Query), Variables: string(b.GraphQL.Variables)}

	case "file":
		if src := string(b.File.Src); src != "" {
			req.BodyFormat = domain.BodyBinary
			req.BinaryFilePath = src
		}

	default:
		raw := string(b.Raw)
		if raw == "" {
			return
		}

		req.Body = raw

		switch strings.ToLower(b.Options.Raw.Language) {
		case "xml":
			req.BodyFormat = domain.BodyXML
		case "text":
			req.BodyFormat = domain.BodyRaw
		default:
			req.BodyFormat = domain.BodyJSON
			if trimmed := strings.TrimSpace(raw); !strings.HasPrefix(trimmed, "{") && !strings.HasPrefix(trimmed, "[") {
				req.BodyFormat = domain.BodyRaw
			}
		}
	}
}
