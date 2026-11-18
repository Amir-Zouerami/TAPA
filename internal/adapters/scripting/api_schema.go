package scripting

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"unicode/utf8"
)

const maxSchemaDepth = 32

// validateSchema checks value against the commonly used subset of JSON Schema (draft 2020-12):
// type, enum, const, properties, required, additionalProperties, items, minItems/maxItems,
// nullable (OpenAPI 3.0), minLength/maxLength, pattern, minimum/maximum (and exclusive forms), and allOf/anyOf/oneOf/not.
// It returns one message per violation, each prefixed with the JSON path.
func validateSchema(value any, schema map[string]any, path string) []string {
	return validateAt(value, schema, path, 0)
}

func validateAt(value any, schema map[string]any, path string, depth int) []string {
	if depth > maxSchemaDepth {
		return []string{path + ": schema is nested too deeply"}
	}

	var problems []string
	add := func(format string, args ...any) { problems = append(problems, path+": "+fmt.Sprintf(format, args...)) }

	// OpenAPI 3.0 writes "may be null" as nullable: true next to the type.
	if nullable, _ := schema["nullable"].(bool); nullable && value == nil {
		return nil
	}

	if t, has := schema["type"]; has && !typeMatches(value, t) {
		add("expected type %v, got %s", t, jsonType(value))

		return problems // every other keyword assumes the type is right
	}

	if enum, ok := schema["enum"].([]any); ok && !containsDeep(enum, value) {
		add("%s is not one of %s", display(value), display(enum))
	}

	if c, has := schema["const"]; has && !deepEqual(c, value) {
		add("expected %s", display(c))
	}

	problems = append(problems, validateNumber(value, schema, path)...)
	problems = append(problems, validateString(value, schema, path)...)

	switch v := value.(type) {
	case map[string]any:
		problems = append(problems, validateObject(v, schema, path, depth)...)
	case []any:
		problems = append(problems, validateArray(v, schema, path, depth)...)
	}

	problems = append(problems, validateCombinators(value, schema, path, depth)...)

	return problems
}

func typeMatches(value any, t any) bool {
	switch want := t.(type) {
	case string:
		return jsonTypeIs(value, want)
	case []any:
		for _, w := range want {
			if s, ok := w.(string); ok && jsonTypeIs(value, s) {
				return true
			}
		}
	}

	return false
}

func jsonTypeIs(value any, want string) bool {
	switch want {
	case "null":
		return value == nil
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "string":
		_, ok := value.(string)
		return ok
	case "array":
		_, ok := value.([]any)
		return ok
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "number":
		_, isStr := value.(string)
		n, ok := toFloat(value)

		return ok && !isStr && !math.IsNaN(n)
	case "integer":
		_, isStr := value.(string)
		n, ok := toFloat(value)

		return ok && !isStr && n == math.Trunc(n)
	}

	return false
}

func jsonType(value any) string {
	for _, t := range []string{"null", "boolean", "string", "array", "object", "integer", "number"} {
		if jsonTypeIs(value, t) {
			return t
		}
	}

	return fmt.Sprintf("%T", value)
}

func containsDeep(list []any, value any) bool {
	for _, item := range list {
		if deepEqual(item, value) {
			return true
		}
	}

	return false
}

func validateNumber(value any, schema map[string]any, path string) []string {
	_, isStr := value.(string)

	n, ok := toFloat(value)
	if !ok || isStr {
		return nil
	}

	var problems []string

	check := func(key string, fails func(n, limit float64) bool, phrase string) {
		if limit, has := toFloat(schema[key]); has && fails(n, limit) {
			problems = append(problems, fmt.Sprintf("%s: %v must be %s %v", path, n, phrase, limit))
		}
	}

	check("minimum", func(n, l float64) bool { return n < l }, ">=")
	check("maximum", func(n, l float64) bool { return n > l }, "<=")
	check("exclusiveMinimum", func(n, l float64) bool { return n <= l }, ">")
	check("exclusiveMaximum", func(n, l float64) bool { return n >= l }, "<")

	return problems
}

func validateString(value any, schema map[string]any, path string) []string {
	s, ok := value.(string)
	if !ok {
		return nil
	}

	var problems []string

	length := utf8.RuneCountInString(s)

	if limit, has := toFloat(schema["minLength"]); has && float64(length) < limit {
		problems = append(problems, fmt.Sprintf("%s: string is shorter than %v characters", path, limit))
	}

	if limit, has := toFloat(schema["maxLength"]); has && float64(length) > limit {
		problems = append(problems, fmt.Sprintf("%s: string is longer than %v characters", path, limit))
	}

	if pattern, has := schema["pattern"].(string); has {
		if re, err := regexp.Compile(pattern); err != nil {
			problems = append(problems, fmt.Sprintf("%s: invalid pattern %q", path, pattern))
		} else if !re.MatchString(s) {
			problems = append(problems, fmt.Sprintf("%s: %s does not match pattern %s", path, display(s), pattern))
		}
	}

	return problems
}

func validateObject(obj map[string]any, schema map[string]any, path string, depth int) []string {
	var problems []string

	if required, ok := schema["required"].([]any); ok {
		for _, r := range required {
			if name, isStr := r.(string); isStr {
				if _, present := obj[name]; !present {
					problems = append(problems, fmt.Sprintf("%s: missing required property %q", path, name))
				}
			}
		}
	}

	props, _ := schema["properties"].(map[string]any)

	names := make([]string, 0, len(obj))
	for k := range obj {
		names = append(names, k)
	}

	sort.Strings(names)

	for _, name := range names {
		child := obj[name]
		childPath := path + "." + name

		if sub, ok := props[name].(map[string]any); ok {
			problems = append(problems, validateAt(child, sub, childPath, depth+1)...)
			continue
		}

		switch extra := schema["additionalProperties"].(type) {
		case bool:
			if !extra {
				problems = append(problems, fmt.Sprintf("%s: unexpected property %q", path, name))
			}
		case map[string]any:
			problems = append(problems, validateAt(child, extra, childPath, depth+1)...)
		}
	}

	return problems
}

func validateArray(arr []any, schema map[string]any, path string, depth int) []string {
	var problems []string

	if limit, has := toFloat(schema["minItems"]); has && float64(len(arr)) < limit {
		problems = append(problems, fmt.Sprintf("%s: array has fewer than %v items", path, limit))
	}

	if limit, has := toFloat(schema["maxItems"]); has && float64(len(arr)) > limit {
		problems = append(problems, fmt.Sprintf("%s: array has more than %v items", path, limit))
	}

	if items, ok := schema["items"].(map[string]any); ok {
		for i, item := range arr {
			problems = append(problems, validateAt(item, items, fmt.Sprintf("%s[%d]", path, i), depth+1)...)
		}
	}

	return problems
}

func validateCombinators(value any, schema map[string]any, path string, depth int) []string {
	var problems []string

	subSchemas := func(key string) []map[string]any {
		raw, _ := schema[key].([]any)
		out := make([]map[string]any, 0, len(raw))

		for _, r := range raw {
			if m, ok := r.(map[string]any); ok {
				out = append(out, m)
			}
		}

		return out
	}

	for _, s := range subSchemas("allOf") {
		problems = append(problems, validateAt(value, s, path, depth+1)...)
	}

	if branches := subSchemas("anyOf"); len(branches) > 0 {
		matched := false

		for _, s := range branches {
			if len(validateAt(value, s, path, depth+1)) == 0 {
				matched = true
				break
			}
		}

		if !matched {
			problems = append(problems, path+": does not match any of the allowed schemas (anyOf)")
		}
	}

	if branches := subSchemas("oneOf"); len(branches) > 0 {
		matches := 0

		for _, s := range branches {
			if len(validateAt(value, s, path, depth+1)) == 0 {
				matches++
			}
		}

		if matches != 1 {
			problems = append(problems, fmt.Sprintf("%s: matches %d of the oneOf schemas, expected exactly 1", path, matches))
		}
	}

	if not, ok := schema["not"].(map[string]any); ok && len(validateAt(value, not, path, depth+1)) == 0 {
		problems = append(problems, path+": must not match the forbidden schema (not)")
	}

	return problems
}
