package openapi

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
)

const (
	maxSchemaDepth = 6
	maxSchemaNodes = 500
	maxEnumValues  = 20
	maxUnionBranch = 5
	maxDescription = 160
)

// responseSchemaJSON returns the JSON Schema (as compact JSON text) of the operation's success
// response: the first 2xx response, else "default", using its JSON body. References are
// resolved. Depth and size are bounded, so recursive or huge schemas stay small. It returns ""
// when the operation documents no JSON response.
func responseSchemaJSON(op *v3.Operation) string {
	if op == nil || op.Responses == nil {
		return ""
	}

	resp := successResponse(op.Responses)
	if resp == nil || resp.Content == nil {
		return ""
	}

	var media *v3.MediaType

	if mt, ok := resp.Content.Get("application/json"); ok {
		media = mt
	} else {
		for pair := resp.Content.First(); pair != nil; pair = pair.Next() {
			if strings.Contains(strings.ToLower(pair.Key()), "json") {
				media = pair.Value()
				break
			}
		}
	}

	if media == nil || media.Schema == nil {
		return ""
	}

	budget := maxSchemaNodes
	converted := convertSchema(media.Schema, 0, &budget, map[*base.Schema]bool{})

	if len(converted) == 0 {
		return ""
	}

	raw, err := json.Marshal(converted)
	if err != nil {
		return ""
	}

	return string(raw)
}

func successResponse(responses *v3.Responses) *v3.Response {
	if responses.Codes != nil {
		var codes []string
		for pair := responses.Codes.First(); pair != nil; pair = pair.Next() {
			if strings.HasPrefix(pair.Key(), "2") {
				codes = append(codes, pair.Key())
			}
		}

		sort.Strings(codes)

		for _, code := range codes {
			if r, ok := responses.Codes.Get(code); ok && r != nil && r.Content != nil && r.Content.Len() > 0 {
				return r
			}
		}
	}

	return responses.Default
}

// convertSchema turns a schema into a plain map holding the parts the editor needs.
func convertSchema(proxy *base.SchemaProxy, depth int, budget *int, path map[*base.Schema]bool) map[string]any {
	if proxy == nil || depth > maxSchemaDepth || *budget <= 0 {
		return nil
	}

	s := proxy.Schema()
	if s == nil || path[s] {
		return nil // unresolved reference, or a schema that contains itself
	}

	*budget--
	path[s] = true
	defer delete(path, s)

	out := map[string]any{}
	applySchemaScalars(s, out)
	applySchemaObjectFields(s, out, depth, budget, path)
	applySchemaCollections(s, out, depth, budget, path)

	return out
}

func applySchemaScalars(s *base.Schema, out map[string]any) {
	types := make([]string, 0, len(s.Type))
	nullable := s.Nullable != nil && *s.Nullable

	for _, t := range s.Type {
		if t == "null" {
			nullable = true
			continue
		}
		types = append(types, t)
	}

	switch len(types) {
	case 0:
	case 1:
		out["type"] = types[0]
	default:
		out["type"] = types
	}

	if nullable {
		out["nullable"] = true
	}
	if s.Format != "" {
		out["format"] = s.Format
	}
	if s.Description != "" {
		out["description"] = clipText(s.Description, maxDescription)
	}
	if len(s.Enum) > 0 {
		var values []any
		for _, node := range s.Enum {
			if len(values) >= maxEnumValues {
				break
			}
			var v any
			if err := node.Decode(&v); err == nil {
				values = append(values, v)
			}
		}
		out["enum"] = values
	}
}

func applySchemaObjectFields(s *base.Schema, out map[string]any, depth int, budget *int, path map[*base.Schema]bool) {
	props := map[string]any{}
	required := append([]string(nil), s.Required...)

	// allOf is a merge: its parts' properties become this object's properties.
	for _, part := range s.AllOf {
		merged := convertSchema(part, depth+1, budget, path)
		if merged == nil {
			continue
		}
		if _, has := out["type"]; !has {
			if t, ok := merged["type"]; ok {
				out["type"] = t
			}
		}
		if mp, ok := merged["properties"].(map[string]any); ok {
			for k, v := range mp {
				props[k] = v
			}
		}
		if mr, ok := merged["required"].([]string); ok {
			required = append(required, mr...)
		}
	}

	if s.Properties != nil {
		for pair := s.Properties.First(); pair != nil; pair = pair.Next() {
			if child := convertSchema(pair.Value(), depth+1, budget, path); child != nil {
				props[pair.Key()] = child
			} else {
				props[pair.Key()] = map[string]any{}
			}
		}
	}

	if len(props) > 0 {
		out["properties"] = props
		if _, has := out["type"]; !has {
			out["type"] = "object"
		}
	}
	if len(required) > 0 {
		out["required"] = dedupe(required)
	}
}

func applySchemaCollections(s *base.Schema, out map[string]any, depth int, budget *int, path map[*base.Schema]bool) {
	if s.Items != nil && s.Items.IsA() {
		if items := convertSchema(s.Items.A, depth+1, budget, path); items != nil {
			out["items"] = items
			if _, has := out["type"]; !has {
				out["type"] = "array"
			}
		}
	}

	if s.AdditionalProperties != nil && s.AdditionalProperties.IsA() {
		if extra := convertSchema(s.AdditionalProperties.A, depth+1, budget, path); extra != nil {
			out["additionalProperties"] = extra
		}
	}

	// A fixed order, so the node budget is spent the same way every time.
	for _, union := range []struct {
		name     string
		branches []*base.SchemaProxy
	}{{"oneOf", s.OneOf}, {"anyOf", s.AnyOf}} {
		var list []any
		for _, b := range union.branches {
			if len(list) >= maxUnionBranch {
				break
			}
			if converted := convertSchema(b, depth+1, budget, path); converted != nil {
				list = append(list, converted)
			}
		}
		if len(list) > 0 {
			out[union.name] = list
		}
	}
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(in))

	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}

	return out
}

func clipText(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")

	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}

	return string(runes[:limit]) + "…"
}
