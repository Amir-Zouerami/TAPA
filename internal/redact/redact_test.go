package redact_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

func TestScrubText_AndKnownSecrets(t *testing.T) {
	raw := `{"access_token":"tok-secret-123","user":"alice"}`
	got := redact.ScrubText(raw)
	assert.NotContains(t, got, "tok-secret-123")
	assert.Contains(t, got, redact.Placeholder)
	assert.Contains(t, got, "alice")

	diff := "- Object {\n-   access_token: 'old-js-tok',\n+   access_token: 'new-js-tok',\n  }"
	gotDiff := redact.ScrubText(diff)
	assert.NotContains(t, gotDiff, "old-js-tok")
	assert.NotContains(t, gotDiff, "new-js-tok")

	assert.Contains(t, redact.ScrubText("header Bearer eyJhbGciOiJIUzI1NiJ9.payload"), redact.Placeholder)
	assert.Contains(t, redact.ScrubText("query ?client_secret=super-val&ok=1"), "client_secret="+redact.Placeholder)
	assert.Contains(t, redact.ScrubText(`"api_key": "quoted-key-123"`), redact.Placeholder)

	out := redact.KnownSecrets(map[string]any{"custom": "my-known-secret-value", "keep": "ok"}, []string{"my-known-secret-value", "ab"})
	m := out.(map[string]any)
	assert.Equal(t, redact.Placeholder, m["custom"])
	assert.Equal(t, "ok", m["keep"])

	res := redact.ScrubExecutionResult(domain.ExecutionResult{
		Body: `{"password":"pw-1"}`,
		ScriptOutput: domain.ScriptOutput{
			Assertions:  []domain.AssertionResult{{Name: "a", Diff: `token: "t-2"`}},
			ConsoleLogs: []string{"api_key=log-secret-5"},
			EnvUpdates:  map[string]string{"access_token": "env-tok-6", "user": "bob"},
		},
	})
	assert.NotContains(t, res.Body, "pw-1")
	assert.NotContains(t, res.ScriptOutput.Assertions[0].Diff, "t-2")
	assert.NotContains(t, res.ScriptOutput.ConsoleLogs[0], "log-secret-5")
	assert.Equal(t, redact.Placeholder, res.ScriptOutput.EnvUpdates["access_token"])
	assert.Equal(t, "bob", res.ScriptOutput.EnvUpdates["user"])
}

func TestScrubEntities_CollectionFolderRequestExampleVariablesURL(t *testing.T) {
	col := redact.ScrubCollection(domain.Collection{
		Name:       "API",
		SharedAuth: domain.AuthConfig{Type: domain.AuthBearer, BearerToken: "col-tok"},
		Variables: []domain.KeyValue{
			{Key: "api_key", Value: "secret-var"},
			{Key: "host", Value: "https://example.test"},
		},
	})
	assert.Equal(t, redact.Placeholder, col.SharedAuth.BearerToken)
	assert.Equal(t, redact.Placeholder, col.Variables[0].Value)
	assert.Equal(t, "https://example.test", col.Variables[1].Value)

	fld := redact.ScrubFolder(domain.Folder{
		SharedAuth:    domain.AuthConfig{Type: domain.AuthBasic, BasicPassword: "pw"},
		SharedHeaders: []domain.KeyValue{{Key: "Authorization", Value: "Basic abc"}},
	})
	assert.Equal(t, redact.Placeholder, fld.SharedAuth.BasicPassword)
	assert.Equal(t, redact.Placeholder, fld.SharedHeaders[0].Value)

	req := redact.ScrubRequestSecrets(domain.Request{
		URL:        "https://user:pass123@example.test/p?token=tok99&page=2#top",
		ProxyURL:   "http://proxyuser:proxypass@127.0.0.1:8080",
		BodyFormat: domain.BodyURLEncoded,
		Body:       "client_secret=formsec&name=alice",
		FormData: []domain.MultipartField{
			{Key: "password", Value: "mpw", FieldType: "text"},
			{Key: "file", Value: "/tmp/a.txt", FieldType: "file"},
		},
	})
	assert.NotContains(t, req.URL, "pass123")
	assert.NotContains(t, req.URL, "tok99")
	assert.Contains(t, req.URL, "page=2#top")
	assert.NotContains(t, req.ProxyURL, "proxypass")
	assert.NotContains(t, req.Body, "formsec")
	assert.Contains(t, req.Body, "name=alice")
	assert.Equal(t, redact.Placeholder, req.FormData[0].Value)
	assert.Equal(t, "/tmp/a.txt", req.FormData[1].Value)

	ex := redact.ScrubExample(domain.RequestExample{
		Headers: []domain.KeyValue{{Key: "Set-Cookie", Value: "sid=abc"}},
		Body:    `{"secret":"s1","ok":true}`,
	})
	assert.Equal(t, redact.Placeholder, ex.Headers[0].Value)
	assert.NotContains(t, ex.Body, "s1")

	report := redact.ScrubCollectionRunReport(domain.CollectionRunReport{
		Items: []domain.CollectionRunItem{
			{URL: "https://example.test?api_key=repkey", Error: "Bearer errtok123"},
		},
	})
	assert.NotContains(t, report.Items[0].URL, "repkey")
	assert.NotContains(t, report.Items[0].Error, "errtok123")

	assert.False(t, redact.IsSensitiveName("author"))
	assert.True(t, redact.IsSensitiveName("authorization"))
	assert.False(t, redact.IsSensitiveName(""))
}

func TestScrubExampleCoversTheWholeSnapshot(t *testing.T) {
	ex := domain.RequestExample{
		Name:       "200 OK",
		StatusCode: 200,
		Headers:    []domain.KeyValue{{Key: "Set-Cookie", Value: "sid=abc", Enabled: true}},
		Cookies:    []domain.KeyValue{{Key: "session", Value: "abc123", Enabled: true, IsSecret: true}},
		Body:       `{"ok":true}`,
		Request: &domain.ExampleRequest{
			Method:  "GET",
			URL:     "https://api.example.com/x?token=hunter2",
			Headers: []domain.KeyValue{{Key: "Authorization", Value: "Bearer hunter2", Enabled: true}},
		},
	}

	got := redact.ScrubExample(ex)

	require.NotNil(t, got.Request)
	assert.Equal(t, redact.Placeholder, got.Request.Headers[0].Value)
	assert.NotContains(t, got.Request.URL, "hunter2")
	assert.Equal(t, redact.Placeholder, got.Cookies[0].Value)
	assert.Equal(t, "Bearer hunter2", ex.Request.Headers[0].Value, "the original is left alone")
	assert.Equal(t, "GET", got.Request.Method)
}

func TestScrubExampleRequestLeavesTheResponseAlone(t *testing.T) {
	ex := domain.RequestExample{
		Headers: []domain.KeyValue{{Key: "X-Trace", Value: "t-1", Enabled: true}},
		Body:    `{"id":7}`,
		Cookies: []domain.KeyValue{{Key: "sid", Value: "abc", Enabled: true, IsSecret: true}},
		Request: &domain.ExampleRequest{
			Method: "POST",
			URL:    "https://api.example.com/login",
			Body:   `{"user":"ada","password":"hunter2"}`,
		},
	}

	got := redact.ScrubExampleRequest(ex)

	assert.NotContains(t, got.Request.Body, "hunter2")
	assert.Contains(t, got.Request.Body, "ada")
	assert.Equal(t, redact.Placeholder, got.Cookies[0].Value)
	assert.Equal(t, `{"id":7}`, got.Body)
	assert.Equal(t, "t-1", got.Headers[0].Value)
}
