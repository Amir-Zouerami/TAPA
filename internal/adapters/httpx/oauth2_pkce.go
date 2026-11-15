package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// OAuth2PKCERequest configures an interactive OAuth 2.0 Authorization Code + PKCE flow.
type OAuth2PKCERequest struct {
	AuthURL      string   `json:"authUrl"`
	TokenURL     string   `json:"tokenUrl"`
	ClientID     string   `json:"clientId"`
	ClientSecret string   `json:"clientSecret"`
	Scopes       []string `json:"scopes"`

	// AccessTypeOffline adds the Google-specific access_type=offline parameter. Leave false for other providers.
	AccessTypeOffline bool `json:"accessTypeOffline,omitempty"`

	// CallbackPort pins the loopback port when the provider requires a pre-registered redirect URI.
	// Zero picks a random free port (RFC 8252).
	CallbackPort int `json:"callbackPort,omitempty"`

	// HTTPClient performs the token exchange (custom CA, proxy). Nil uses a client with a 15 s timeout.
	HTTPClient *http.Client `json:"-"`

	// Optional testing hook: if non-nil, called with the generated authorization URL instead of opening the OS browser.
	OpenURLFunc func(authURL string) error `json:"-"`
}

// StartOAuth2PKCE runs the PKCE flow and returns only the access token.
func StartOAuth2PKCE(ctx context.Context, req OAuth2PKCERequest) (string, error) {
	tok, err := StartOAuth2PKCEToken(ctx, req)
	if err != nil {
		return "", err
	}

	return tok.AccessToken, nil
}

// StartOAuth2PKCEToken launches a loopback HTTP callback listener on 127.0.0.1, opens the
// authorization URL with S256 PKCE challenge & CSRF state, and exchanges the returned code.
// The full token (refresh token, expiry, ID token) is returned so callers can refresh it later.
func StartOAuth2PKCEToken(ctx context.Context, req OAuth2PKCERequest) (*oauth2.Token, error) {
	if strings.TrimSpace(req.AuthURL) == "" || strings.TrimSpace(req.TokenURL) == "" || strings.TrimSpace(req.ClientID) == "" {
		return nil, fmt.Errorf("authUrl, tokenUrl, and clientId are required for PKCE")
	}

	if err := validateOAuthURL(req.AuthURL, "authUrl"); err != nil {
		return nil, err
	}

	if err := validateOAuthURL(req.TokenURL, "tokenUrl"); err != nil {
		return nil, err
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", req.CallbackPort))
	if err != nil {
		return nil, fmt.Errorf("start oauth2 loopback listener: %w", err)
	}

	defer ln.Close()

	redirectURL := fmt.Sprintf("http://%s/callback", ln.Addr().String())
	verifier := oauth2.GenerateVerifier()

	stateBytes := make([]byte, 16)
	if _, err := rand.Read(stateBytes); err != nil {
		return nil, fmt.Errorf("generate oauth2 state: %w", err)
	}

	state := hex.EncodeToString(stateBytes)

	cfg := &oauth2.Config{
		ClientID:     req.ClientID,
		ClientSecret: req.ClientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  req.AuthURL,
			TokenURL: req.TokenURL,
		},
		RedirectURL: redirectURL,
		Scopes:      req.Scopes,
	}

	authOpts := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier)}
	if req.AccessTypeOffline {
		authOpts = append(authOpts, oauth2.AccessTypeOffline)
	}

	authURL := cfg.AuthCodeURL(state, authOpts...)

	type callbackResult struct {
		code string
		err  error
	}

	resCh := make(chan callbackResult, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		// Validate CSRF state first so stray local requests cannot abort or inject into the flow.
		if q.Get("state") != state {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Invalid OAuth2 state"))
			return
		}

		if errParam := q.Get("error"); errParam != "" {
			desc := q.Get("error_description")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, "<h3>Authorization failed</h3><p>%s: %s</p>", html.EscapeString(errParam), html.EscapeString(desc))
			select {
			case resCh <- callbackResult{err: fmt.Errorf("oauth2 error %s: %s", errParam, desc)}:
			default:
			}

			return
		}

		code := q.Get("code")
		if code == "" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte("Missing authorization code"))
			select {
			case resCh <- callbackResult{err: errors.New("missing authorization code")}:
			default:
			}

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<h3>TAPA Authorization Complete</h3><p>You can close this browser tab and return to TAPA.</p>"))
		select {
		case resCh <- callbackResult{code: code}:
		default:
		}
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	openFn := req.OpenURLFunc
	if openFn == nil {
		openFn = openSystemBrowser
	}

	if err := openFn(authURL); err != nil {
		return nil, fmt.Errorf("open browser for oauth2: %w", err)
	}

	waitCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	select {
	case <-waitCtx.Done():
		return nil, fmt.Errorf("oauth2 PKCE timed out or cancelled: %w", waitCtx.Err())
	case cb := <-resCh:
		if cb.err != nil {
			return nil, cb.err
		}

		client := req.HTTPClient
		if client == nil {
			client = &http.Client{Timeout: 15 * time.Second}
		}

		exchangeCtx := context.WithValue(waitCtx, oauth2.HTTPClient, client)
		tok, err := cfg.Exchange(exchangeCtx, cb.code, oauth2.VerifierOption(verifier))
		if err != nil {
			return nil, fmt.Errorf("exchange authorization code: %w", err)
		}

		return tok, nil
	}
}

func openSystemBrowser(targetURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", targetURL)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	default:
		cmd = exec.Command("xdg-open", targetURL)
	}

	if err := cmd.Start(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("no browser launcher found (%s); open this URL manually: %s", cmd.Path, targetURL)
		}

		return err
	}

	go func() { _ = cmd.Wait() }() // reap the launcher so it does not linger as a zombie
	return nil
}

func validateOAuthURL(raw, field string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("%s must be a valid http:// or https:// URL", field)
	}

	return nil
}
