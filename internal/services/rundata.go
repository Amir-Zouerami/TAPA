package services

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	// maxRunDataBytes bounds the data file of a collection run.
	maxRunDataBytes = 4 << 20

	// maxRunDataRows bounds the iterations of one run.
	maxRunDataRows = 1000

	// maxRunDataColumns bounds the variables one row can define.
	maxRunDataColumns = 200
)

// ParseRunData reads the data of a collection run: either CSV whose first line names the columns,
// or a JSON array of flat objects. Every value becomes a string variable; JSON numbers keep their
// written form, booleans become "true"/"false", null becomes "", and nested values are kept as
// compact JSON. An empty input yields no rows (a plain run).
func ParseRunData(raw string) ([]map[string]string, error) {
	raw = strings.TrimPrefix(raw, "\uFEFF")

	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}

	if len(raw) > maxRunDataBytes {
		return nil, fmt.Errorf("run data is larger than %d MB", maxRunDataBytes>>20)
	}

	var (
		rows []map[string]string
		err  error
	)

	if trimmed[0] == '[' || trimmed[0] == '{' {
		rows, err = parseJSONRunData(trimmed)
	} else {
		rows, err = parseCSVRunData(raw)
	}

	if err != nil {
		return nil, err
	}

	if len(rows) > maxRunDataRows {
		return nil, fmt.Errorf("run data has %d rows; the limit is %d", len(rows), maxRunDataRows)
	}

	return rows, nil
}

func parseCSVRunData(raw string) ([]map[string]string, error) {
	r := csv.NewReader(strings.NewReader(raw))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}

	if len(header) > maxRunDataColumns {
		return nil, fmt.Errorf("run data has %d columns; the limit is %d", len(header), maxRunDataColumns)
	}

	names := make([]string, len(header))
	seen := make(map[string]bool, len(header))

	for i, h := range header {
		h = strings.TrimSpace(h)
		if h == "" {
			return nil, fmt.Errorf("CSV column %d has no name; the first line must name every column", i+1)
		}

		if seen[h] {
			return nil, fmt.Errorf("CSV column %q appears twice", h)
		}

		seen[h] = true
		names[i] = h
	}

	var rows []map[string]string

	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("read CSV row %d: %w", len(rows)+2, err)
		}

		if len(rec) == 1 && strings.TrimSpace(rec[0]) == "" {
			continue // blank line
		}

		if len(rows) >= maxRunDataRows {
			return nil, fmt.Errorf("run data has more than %d rows", maxRunDataRows)
		}

		row := make(map[string]string, len(names))

		for i, name := range names {
			if i < len(rec) {
				row[name] = rec[i]
			} else {
				row[name] = ""
			}
		}

		rows = append(rows, row)
	}

	return rows, nil
}

func parseJSONRunData(text string) ([]map[string]string, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()

	var parsed any
	if err := dec.Decode(&parsed); err != nil {
		return nil, fmt.Errorf("run data is not valid JSON: %w", err)
	}

	items, ok := parsed.([]any)
	if !ok {
		// A single object is one iteration.
		items = []any{parsed}
	}

	if len(items) > maxRunDataRows {
		return nil, fmt.Errorf("run data has %d rows; the limit is %d", len(items), maxRunDataRows)
	}

	rows := make([]map[string]string, 0, len(items))

	for i, item := range items {
		obj, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("run data row %d is not a JSON object", i+1)
		}

		if len(obj) > maxRunDataColumns {
			return nil, fmt.Errorf("run data row %d has %d fields; the limit is %d", i+1, len(obj), maxRunDataColumns)
		}

		row := make(map[string]string, len(obj))

		for k, v := range obj {
			name := strings.TrimSpace(k)
			if name == "" {
				return nil, fmt.Errorf("run data row %d has an empty field name", i+1)
			}

			row[name] = runDataString(v)
		}

		rows = append(rows, row)
	}

	return rows, nil
}

func runDataString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case json.Number:
		return t.String()
	case bool:
		if t {
			return "true"
		}

		return "false"
	default:
		var buf bytes.Buffer

		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)

		if err := enc.Encode(t); err != nil {
			return ""
		}

		return strings.TrimRight(buf.String(), "\n")
	}
}
