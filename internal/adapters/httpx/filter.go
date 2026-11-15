package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/itchyny/gojq"
)

const (
	filterTimeout    = 5 * time.Second
	filterMaxResults = 1_000_000
)

// FilterJSON runs a jq query (via gojq) against a JSON payload in Go so large responses can be
// filtered without shipping or parsing megabytes in the WebView.
//
// The expression language is jq. As a convenience a leading JSONPath-style "$" is accepted
// ("$.a.b", "$[0]"), but JSONPath filters such as "$..x" or "$.a[?(@.b)]" are not supported.
// Large integers keep full precision. The process environment is not visible to expressions
// ("env" and "$ENV" are empty).
func FilterJSON(rawJSON string, queryExpr string) (string, error) {
	expr := normalizeQuery(queryExpr)

	dec := json.NewDecoder(strings.NewReader(rawJSON))
	dec.UseNumber()

	var decoded any
	if err := dec.Decode(&decoded); err != nil {
		return "", fmt.Errorf("response is not valid JSON: %w", err)
	}

	input := normalizeNumbers(decoded)

	query, err := gojq.Parse(expr)
	if err != nil {
		return "", fmt.Errorf("invalid jq expression: %w", err)
	}

	code, err := gojq.Compile(query, gojq.WithEnvironLoader(func() []string { return nil }))
	if err != nil {
		return "", fmt.Errorf("invalid jq expression: %w", err)
	}

	runCtx, cancel := context.WithTimeout(context.Background(), filterTimeout)
	defer cancel()

	results := make([]any, 0)
	iter := code.RunWithContext(runCtx, input)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}

		if err, isErr := v.(error); isErr {
			return "", err
		}

		if len(results) >= filterMaxResults {
			return "", fmt.Errorf("filter produced more than %d results", filterMaxResults)
		}

		results = append(results, v)
	}

	var out any = results
	if len(results) == 1 {
		out = results[0]
	}

	formatted, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", err
	}

	return string(formatted), nil
}

// normalizeNumbers converts json.Number values into the integer and float types gojq computes
// with, keeping integers beyond 2^53 exact (int, then *big.Int) instead of rounding to float64.
func normalizeNumbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		if i, err := strconv.ParseInt(string(t), 10, 0); err == nil {
			return int(i)
		}

		if b, ok := new(big.Int).SetString(string(t), 10); ok {
			return b
		}

		f, _ := t.Float64()
		return f

	case []any:
		for i := range t {
			t[i] = normalizeNumbers(t[i])
		}

		return t

	case map[string]any:
		for k := range t {
			t[k] = normalizeNumbers(t[k])
		}

		return t

	default:
		return v
	}
}

// normalizeQuery turns the optional JSONPath-style prefix into jq syntax.
func normalizeQuery(queryExpr string) string {
	expr := strings.TrimSpace(queryExpr)

	switch {
	case expr == "" || expr == "$":
		return "."
	case strings.HasPrefix(expr, "$."):
		return strings.TrimPrefix(expr, "$")
	case strings.HasPrefix(expr, "$["):
		// "[0]" alone would build an array in jq; indexing needs the leading dot.
		return "." + strings.TrimPrefix(expr, "$")
	default:
		return expr
	}
}

// PrettyFormatJSON indents a JSON string in Go.
func PrettyFormatJSON(raw string) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(raw), "", "  "); err != nil {
		return "", err
	}

	return buf.String(), nil
}
