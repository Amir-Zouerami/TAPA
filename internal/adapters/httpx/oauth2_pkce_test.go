package httpx_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
)

func TestStartOAuth2PKCE_EndToEndLoopback(t *testing.T) {
	var seenChallenge string
	var seenVerifier string

	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_ = r.ParseForm()
			seenVerifier = r.Form.Get("code_verifier")
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "pkce-access-token-123",
				"token_type":   "Bearer",
				"expires_in":   3600,
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer idp.Close()

	token, err := httpx.StartOAuth2PKCE(context.Background(), httpx.OAuth2PKCERequest{
		AuthURL:  idp.URL + "/authorize",
		TokenURL: idp.URL + "/token",
		ClientID: "tapa-client",
		Scopes:   []string{"read", "write"},
		OpenURLFunc: func(authURL string) error {
			parsed, pErr := url.Parse(authURL)
			if pErr != nil {
				return pErr
			}
			q := parsed.Query()
			seenChallenge = q.Get("code_challenge")
			cbURL := q.Get("redirect_uri") + "?code=auth-code-99&state=" + url.QueryEscape(q.Get("state"))
			go func() {
				resp, gErr := http.Get(cbURL) // #nosec G107 -- local loopback test callback
				if gErr == nil {
					_ = resp.Body.Close()
				}
			}()
			return nil
		},
	})
	require.NoError(t, err)
	assert.Equal(t, "pkce-access-token-123", token)
	assert.NotEmpty(t, seenChallenge)
	assert.NotEmpty(t, seenVerifier)
}
