package httpx

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// maxCachedTokenSources bounds the OAuth2 client-credentials token cache.
const maxCachedTokenSources = 32

// tokenCache keeps one reusable oauth2.TokenSource per (token URL, client, secret, scope) so the
// token is fetched once and refreshed only when it nears expiry.
type tokenCache struct {
	mu      sync.Mutex
	sources map[string]oauth2.TokenSource
}

func newTokenCache() *tokenCache {
	return &tokenCache{sources: make(map[string]oauth2.TokenSource)}
}

// token returns a valid access token for cfg, fetching through client when none is cached.
func (c *tokenCache) token(ctx context.Context, cfg clientcredentials.Config, client *http.Client) (string, error) {
	secretSum := sha256.Sum256([]byte(cfg.ClientSecret))
	key := strings.Join([]string{
		cfg.TokenURL, cfg.ClientID, hex.EncodeToString(secretSum[:]), strings.Join(cfg.Scopes, " "),
	}, "\x00")

	c.mu.Lock()
	source, ok := c.sources[key]
	if !ok {
		if len(c.sources) >= maxCachedTokenSources {
			c.sources = make(map[string]oauth2.TokenSource)
		}

		// The source outlives this request, so it must not inherit the request's cancellation.
		bgCtx := context.WithValue(context.WithoutCancel(ctx), oauth2.HTTPClient, client)
		source = oauth2.ReuseTokenSource(nil, cfg.TokenSource(bgCtx))
		c.sources[key] = source
	}

	c.mu.Unlock()

	tok, err := source.Token()
	if err != nil {
		// A failed exchange must not stay cached (wrong secret, transient outage).
		c.mu.Lock()
		delete(c.sources, key)
		c.mu.Unlock()

		return "", err
	}

	return tok.AccessToken, nil
}

// applyAuth signs or decorates httpReq according to the request's auth scheme.
func (e *Executor) applyAuth(
	ctx context.Context,
	httpReq *http.Request,
	auth domain.AuthConfig,
	scopes domain.VariableScope,
	payload []byte,
	authClient *http.Client,
) error {
	switch auth.Type {
	case domain.AuthBearer:
		tok, _ := domain.ResolveTemplate(auth.BearerToken, scopes)
		setBearer(httpReq, tok)
		return nil

	case domain.AuthBasic:
		applyBasic(httpReq, auth, scopes)
		return nil

	case domain.AuthAPIKey:
		applyAPIKey(httpReq, auth, scopes)
		return nil

	case domain.AuthOAuth2:
		return e.applyOAuth2(ctx, httpReq, auth, scopes, authClient)

	case domain.AuthAWSSigV4:
		return applySigV4(ctx, httpReq, auth, scopes, payload)

	default:
		// none, inherit and digest (answered after the 401 challenge) add nothing up front.
		return nil
	}
}

func setBearer(httpReq *http.Request, token string) {
	if token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+token)
	}
}

func applyBasic(httpReq *http.Request, auth domain.AuthConfig, scopes domain.VariableScope) {
	user, _ := domain.ResolveTemplate(auth.BasicUsername, scopes)
	pass, _ := domain.ResolveTemplate(auth.BasicPassword, scopes)

	cred := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
	httpReq.Header.Set("Authorization", "Basic "+cred)
}

func applyAPIKey(httpReq *http.Request, auth domain.AuthConfig, scopes domain.VariableScope) {
	name, _ := domain.ResolveTemplate(auth.APIKeyName, scopes)
	val, _ := domain.ResolveTemplate(auth.APIKeyValue, scopes)
	if name == "" {
		return
	}

	if auth.APIKeyIn == "query" {
		httpReq.URL.RawQuery = setQueryParam(httpReq.URL.RawQuery, name, val)
		return
	}

	httpReq.Header.Set(name, val)
}

// applyOAuth2 sends a configured access token, or fetches one with the client-credentials grant.
func (e *Executor) applyOAuth2(
	ctx context.Context,
	httpReq *http.Request,
	auth domain.AuthConfig,
	scopes domain.VariableScope,
	authClient *http.Client,
) error {
	tok, _ := domain.ResolveTemplate(auth.OAuth2Token, scopes)

	if tok == "" && auth.OAuth2TokenURL != "" && auth.OAuth2ClientID != "" {
		tokenURL, _ := domain.ResolveTemplate(auth.OAuth2TokenURL, scopes)
		clientID, _ := domain.ResolveTemplate(auth.OAuth2ClientID, scopes)
		secret, _ := domain.ResolveTemplate(auth.OAuth2Secret, scopes)
		scope, _ := domain.ResolveTemplate(auth.OAuth2Scope, scopes)

		cfg := clientcredentials.Config{
			ClientID:     clientID,
			ClientSecret: secret,
			TokenURL:     tokenURL,
			Scopes:       strings.Fields(scope),
		}

		fetched, err := e.tokens.token(ctx, cfg, authClient)
		if err != nil {
			return fmt.Errorf("oauth2 token exchange: %w", err)
		}

		tok = fetched
	}

	setBearer(httpReq, tok)
	return nil
}

// applySigV4 signs the request with AWS Signature Version 4.
func applySigV4(ctx context.Context, httpReq *http.Request, auth domain.AuthConfig, scopes domain.VariableScope, payload []byte) error {
	accessKey, _ := domain.ResolveTemplate(auth.AWSAccessKey, scopes)
	secretKey, _ := domain.ResolveTemplate(auth.AWSSecretKey, scopes)
	sessionToken, _ := domain.ResolveTemplate(auth.AWSSessionToken, scopes)
	region, _ := domain.ResolveTemplate(auth.AWSRegion, scopes)
	service, _ := domain.ResolveTemplate(auth.AWSService, scopes)

	if region == "" {
		region = "us-east-1"
	}

	if service == "" {
		service = "execute-api"
	}

	sum := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(sum[:])

	// S3 expects the canonical path to be escaped once; every other service escapes twice.
	signer := v4.NewSigner(func(o *v4.SignerOptions) {
		o.DisableURIPathEscaping = service == "s3"
	})

	creds := aws.Credentials{AccessKeyID: accessKey, SecretAccessKey: secretKey, SessionToken: sessionToken}
	return signer.SignHTTP(ctx, creds, httpReq, payloadHash, service, region, time.Now().UTC())
}
