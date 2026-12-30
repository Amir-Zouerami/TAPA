package updates

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func checkerFor(t *testing.T, status int, body string) *Checker {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "TAPA-update-check", r.Header.Get("User-Agent"))
		assert.Empty(t, r.Header.Get("Authorization"))
		assert.Empty(t, r.Header.Get("Cookie"))
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c := NewChecker()
	c.url = srv.URL

	return c
}

func TestLatestReadsTheRelease(t *testing.T) {
	c := checkerFor(t, 200, `{"tag_name":"v1.2.0","html_url":"https://github.com/Amir-Zouerami/TAPA/releases/tag/v1.2.0","body":"notes","published_at":"2026-12-29T00:00:00Z"}`)

	got, err := c.Latest(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "v1.2.0", got.Tag)
	assert.Equal(t, "https://github.com/Amir-Zouerami/TAPA/releases/tag/v1.2.0", got.URL)
	assert.Equal(t, "notes", got.Notes)
}

func TestLatestTrimsLongNotes(t *testing.T) {
	c := checkerFor(t, 200, `{"tag_name":"v1.2.0","body":"`+strings.Repeat("é", 9000)+`"}`)

	got, err := c.Latest(context.Background())
	require.NoError(t, err)
	assert.Len(t, []rune(got.Notes), maxNotesRunes)
}

func TestLatestExplainsFailures(t *testing.T) {
	_, err := checkerFor(t, 404, `{}`).Latest(context.Background())
	assert.ErrorContains(t, err, "no TAPA release has been published yet")

	_, err = checkerFor(t, 403, `{}`).Latest(context.Background())
	assert.ErrorContains(t, err, "status 403")

	_, err = checkerFor(t, 200, `not json`).Latest(context.Background())
	assert.ErrorContains(t, err, "could not be read")

	_, err = checkerFor(t, 200, `{"html_url":"x"}`).Latest(context.Background())
	assert.ErrorContains(t, err, "named no release")
}
