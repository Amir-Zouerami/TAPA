package httpx_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestWorkspaceCookieJar_PersistsAcrossRequestsAndDeletes(t *testing.T) {
	var seenCookie string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			http.SetCookie(w, &http.Cookie{
				Name:     "sid",
				Value:    "abc-123",
				Path:     "/",
				HttpOnly: true,
			})
			w.WriteHeader(http.StatusOK)
		case "/me":
			if c, err := r.Cookie("sid"); err == nil {
				seenCookie = c.Value
			}
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	exec := httpx.NewExecutor()
	ctx := context.Background()

	_, err := exec.Execute(ctx, domain.Request{
		ID:        "login",
		Method:    domain.MethodGET,
		URL:       srv.URL + "/login",
		VerifySSL: true,
	}, domain.VariableScope{})
	require.NoError(t, err)

	cookies := exec.CookieJar().ListCookies()
	require.Len(t, cookies, 1)
	assert.Equal(t, "sid", cookies[0].Name)
	assert.Equal(t, "abc-123", cookies[0].Value)
	assert.True(t, cookies[0].HTTPOnly)

	_, err = exec.Execute(ctx, domain.Request{
		ID:        "me",
		Method:    domain.MethodGET,
		URL:       srv.URL + "/me",
		VerifySSL: true,
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "abc-123", seenCookie)

	exec.CookieJar().DeleteCookie(cookies[0].Domain, cookies[0].Path, cookies[0].Name)
	assert.Empty(t, exec.CookieJar().ListCookies())

	// Verify the host-only cookie was also evicted from the underlying net/http/cookiejar.Jar.
	seenCookie = ""
	_, err = exec.Execute(ctx, domain.Request{
		ID:        "me-after-delete",
		Method:    domain.MethodGET,
		URL:       srv.URL + "/me",
		VerifySSL: true,
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Empty(t, seenCookie)
}
