package redact

import (
	"regexp"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

var (
	jsonPairPattern     = regexp.MustCompile(`"([A-Za-z0-9_.-]+)"(\s*:\s*)"((?:[^"\\]|\\.)*)"`)
	jsSinglePairPattern = regexp.MustCompile(`\b([A-Za-z0-9_.-]+)(\s*:\s*)'((?:[^'\\]|\\.)*)'`)
	jsDoublePairPattern = regexp.MustCompile(`\b([A-Za-z0-9_.-]+)(\s*:\s*)"((?:[^"\\]|\\.)*)"`)
	kvPairPattern       = regexp.MustCompile(`\b([A-Za-z0-9_.-]+)=([^\s&,;"'<>]+)`)
	authSchemePattern   = regexp.MustCompile(`(?i)\b(Bearer|Basic)\s+([A-Za-z0-9._~+/=-]{6,})`)
)

// ScrubText redacts secrets from arbitrary text (diffs, expected/actual values, logs, errors).
// Valid JSON goes through ScrubResponseBody; non-JSON text is scanned for sensitive key/value
// fragments, query parameters, and Bearer/Basic credentials.
func ScrubText(text string) string {
	if strings.TrimSpace(text) == "" {
		return text
	}

	out := ScrubResponseBody(text)
	if out != text {
		return authSchemePattern.ReplaceAllString(out, "${1} "+Placeholder)
	}

	out = jsonPairPattern.ReplaceAllStringFunc(out, func(match string) string {
		parts := jsonPairPattern.FindStringSubmatch(match)
		if len(parts) != 4 || parts[3] == "" || parts[3] == Placeholder || templateOnly.MatchString(parts[3]) {
			return match
		}

		if IsSensitiveName(parts[1]) {
			return `"` + parts[1] + `"` + parts[2] + `"` + Placeholder + `"`
		}

		return match
	})

	out = jsSinglePairPattern.ReplaceAllStringFunc(out, func(match string) string {
		parts := jsSinglePairPattern.FindStringSubmatch(match)
		if len(parts) != 4 || parts[3] == "" || parts[3] == Placeholder || templateOnly.MatchString(parts[3]) {
			return match
		}

		if IsSensitiveName(parts[1]) {
			return parts[1] + parts[2] + `'` + Placeholder + `'`
		}

		return match
	})

	out = jsDoublePairPattern.ReplaceAllStringFunc(out, func(match string) string {
		parts := jsDoublePairPattern.FindStringSubmatch(match)
		if len(parts) != 4 || parts[3] == "" || parts[3] == Placeholder || templateOnly.MatchString(parts[3]) {
			return match
		}

		if IsSensitiveName(parts[1]) {
			return parts[1] + parts[2] + `"` + Placeholder + `"`
		}

		return match
	})

	out = kvPairPattern.ReplaceAllStringFunc(out, func(match string) string {
		parts := kvPairPattern.FindStringSubmatch(match)
		if len(parts) != 3 || parts[2] == "" || parts[2] == Placeholder || templateOnly.MatchString(parts[2]) {
			return match
		}

		if IsSensitiveName(parts[1]) {
			return parts[1] + "=" + Placeholder
		}

		return match
	})

	return authSchemePattern.ReplaceAllString(out, "${1} "+Placeholder)
}

// ScrubAssertionResult returns a copy of a with Expected, Actual, Diff, and Error scrubbed.
func ScrubAssertionResult(a domain.AssertionResult) domain.AssertionResult {
	a.Expected = ScrubText(a.Expected)
	a.Actual = ScrubText(a.Actual)
	a.Diff = ScrubText(a.Diff)
	a.Error = ScrubText(a.Error)

	return a
}

// ScrubAssertions returns a scrubbed copy of an assertion slice.
func ScrubAssertions(items []domain.AssertionResult) []domain.AssertionResult {
	if len(items) == 0 {
		return nil
	}

	out := make([]domain.AssertionResult, len(items))
	for i, a := range items {
		out[i] = ScrubAssertionResult(a)
	}

	return out
}

// ScrubExecutionResult returns a copy of res safe for external consumers.
func ScrubExecutionResult(res domain.ExecutionResult) domain.ExecutionResult {
	res.Body = ScrubText(res.Body)
	res.Headers = scrubKeyValues(res.Headers, true)
	res.Cookies = scrubKeyValues(res.Cookies, true)
	res.ScriptOutput.Assertions = ScrubAssertions(res.ScriptOutput.Assertions)

	if len(res.ScriptOutput.ConsoleLogs) > 0 {
		logs := make([]string, len(res.ScriptOutput.ConsoleLogs))
		for i, line := range res.ScriptOutput.ConsoleLogs {
			logs[i] = ScrubText(line)
		}

		res.ScriptOutput.ConsoleLogs = logs
	}

	if len(res.ScriptOutput.EnvUpdates) > 0 {
		updates := make(map[string]string, len(res.ScriptOutput.EnvUpdates))
		for k, v := range res.ScriptOutput.EnvUpdates {
			if IsSensitiveName(k) && v != "" && !templateOnly.MatchString(v) {
				updates[k] = Placeholder
			} else {
				updates[k] = ScrubText(v)
			}
		}

		res.ScriptOutput.EnvUpdates = updates
	}

	res.ScriptOutput.ScriptError = ScrubText(res.ScriptOutput.ScriptError)

	return res
}

// ScrubCollectionRunReport returns a copy of report with item errors and assertions scrubbed.
func ScrubCollectionRunReport(report domain.CollectionRunReport) domain.CollectionRunReport {
	if len(report.Items) == 0 {
		return report
	}

	items := make([]domain.CollectionRunItem, len(report.Items))
	for i, it := range report.Items {
		it.URL = ScrubURL(it.URL)
		it.Error = ScrubText(it.Error)
		it.Assertions = ScrubAssertions(it.Assertions)
		items[i] = it
	}

	report.Items = items

	return report
}
