package httpx

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

const authClientTimeout = 15 * time.Second

// Executor implements ports.RequestExecutor using net/http, http3, httptrace, and compression decoders.
//
// It keeps per-process state shared by all executions: the session cookie jar, a pool of
// transports, a cache of OAuth2 client-credentials tokens, and a bounded cache of full response
// bodies for server-side filtering (see FilterJSONByID).
type Executor struct {
	jar        *WorkspaceCookieJar
	transports *transportPool
	tokens     *tokenCache
	bodies     *bodyCache
	rawBodies  *bodyCache

	clockMu  sync.Mutex
	lastExec time.Time
}

// NewExecutor creates a configured HTTP transport executor with a persistent session cookie jar.
func NewExecutor() *Executor {
	return &Executor{
		jar:        NewWorkspaceCookieJar(),
		transports: newTransportPool(),
		tokens:     newTokenCache(),
		bodies:     newBodyCache(maxCachedBodies, maxCachedBodyBytes, maxCachedSingleBody),
		rawBodies:  newBodyCache(maxRawBodies, maxRawBodyBytes, maxRawSingleBody),
	}
}

// Close releases idle connections held by pooled transports.
func (e *Executor) Close() {
	e.transports.closeAll()
}

// CookieJar returns the workspace session cookie jar for inspection and management.
func (e *Executor) CookieJar() *WorkspaceCookieJar {
	return e.jar
}

// CookieStore exposes the cookie jar through the port interface (nil when the executor has none).
func (e *Executor) CookieStore() ports.CookieStore {
	if e.jar == nil {
		return nil
	}

	return e.jar
}

// FullBody returns the complete body of a truncated response (see ResponseID), if still cached.
func (e *Executor) FullBody(id string) (string, bool) {
	b, ok := e.bodies.get(id)
	return string(b), ok
}

// RawBody returns the payload of a recent response exactly as received (after content decoding),
// identified like ResponseID. It is what "save response to file" writes, so binary downloads and
// non-UTF-8 text survive unchanged. ErrBodyNotCached once the response was evicted.
func (e *Executor) RawBody(id string) ([]byte, error) {
	b, ok := e.rawBodies.get(id)
	if !ok {
		return nil, ErrBodyNotCached
	}

	return b, nil
}

// FilterJSONByID runs a jq expression against the cached full body of a truncated response, so
// large payloads can be filtered without ever shipping them to the WebView. It returns
// ErrBodyNotCached when the body was evicted or the response was not truncated.
func (e *Executor) FilterJSONByID(id, queryExpr string) (string, error) {
	body, ok := e.bodies.get(id)
	if !ok {
		return "", ErrBodyNotCached
	}

	return FilterJSON(string(body), queryExpr)
}

// Execute resolves variables, builds and sends the request (auth, redirects, digest retry),
// decodes the response, and returns the ExecutionResult with network timing.
//
// Built-in generators such as {{$uuid}} are evaluated once per execution. Unresolved variables
// are sent literally; use UnresolvedVariables for a pre-flight check. When the inline body is
// truncated, the full body is cached under ResponseID(result).
func (e *Executor) Execute(ctx context.Context, req domain.Request, scopes domain.VariableScope) (domain.ExecutionResult, error) {
	reqCtx, cancel := context.WithTimeout(ctx, requestTimeout(req))
	defer cancel()

	scopes = freezeBuiltins(req, scopes)

	httpReq, body, err := newHTTPRequest(reqCtx, req, scopes)
	if err != nil {
		return domain.ExecutionResult{}, err
	}

	rt, authClient, cleanup, err := e.selectTransport(req, httpReq)
	if err != nil {
		return domain.ExecutionResult{}, err
	}

	defer cleanup()

	if err := e.applyAuth(reqCtx, httpReq, req.Auth, scopes, body.bytes, authClient); err != nil {
		return domain.ExecutionResult{}, fmt.Errorf("apply auth: %w", err)
	}

	policy := newRedirectPolicy(req, scopes)
	client := &http.Client{
		Transport:     rt,
		Jar:           scopedJar{base: e.jar, skip: explicitCookies(req, scopes)},
		CheckRedirect: policy.checkRedirect,
	}

	tracer := &timingTracer{}
	httpReq = httpReq.WithContext(contextWithTrace(httpReq.Context(), tracer))

	overallStart := time.Now()
	resp, finalReq, err := e.send(client, httpReq, req, scopes, body.bytes)
	if err != nil {
		return domain.ExecutionResult{}, err
	}

	defer resp.Body.Close()

	read, err := readResponseBody(resp)
	if err != nil {
		return domain.ExecutionResult{}, fmt.Errorf("read response: %w", err)
	}

	overallEnd := time.Now()

	return e.buildResult(resp, finalReq, read, resultContext{
		waterfall:   tracer.waterfall(overallStart, overallEnd),
		hops:        policy.hops,
		wireHeaders: tracer.capturedWireHeaders(),
		bodyPreview: body.preview,
		proxyUsed:   proxyUsedFor(req, httpReq.URL),
	}), nil
}

func requestTimeout(req domain.Request) time.Duration {
	if req.TimeoutMs > 0 {
		return time.Duration(req.TimeoutMs) * time.Millisecond
	}

	return 30 * time.Second
}

// selectTransport picks the round tripper for the request. It also returns the client used for
// OAuth2 token exchanges, which always goes through the pooled HTTP/1-2 transport (the optional
// HTTP/3 transport is closed when the request ends, so it cannot serve cached token sources).
func (e *Executor) selectTransport(req domain.Request, httpReq *http.Request) (http.RoundTripper, *http.Client, func(), error) {
	pooled, err := e.transports.get(req)
	if err != nil {
		return nil, nil, nil, err
	}

	authClient := &http.Client{Transport: pooled, Timeout: authClientTimeout}

	// HTTP/3 has no proxy support, so a configured proxy keeps the request on HTTP/1-2 rather
	// than silently bypassing the proxy.
	wantsH3 := req.PreferHTTP3 && strings.EqualFold(httpReq.URL.Scheme, "https") && proxyUsedFor(req, httpReq.URL) == ""
	if !wantsH3 {
		return pooled, authClient, func() {}, nil
	}

	h3, err := newHTTP3Transport(req)
	if err != nil {
		return nil, nil, nil, err
	}

	return h3, authClient, func() { _ = h3.Close() }, nil
}

// send performs the request, then answers a Digest challenge once if the scheme is configured.
// It returns the response and the request that produced it (after any redirects or retry).
func (e *Executor) send(
	client *http.Client,
	httpReq *http.Request,
	req domain.Request,
	scopes domain.VariableScope,
	payload []byte,
) (*http.Response, *http.Request, error) {
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, nil, describeSendError(err, req)
	}

	finalReq := httpReq
	if resp.Request != nil {
		finalReq = resp.Request
	}

	if resp.StatusCode != http.StatusUnauthorized || req.Auth.Type != domain.AuthDigest {
		return resp, finalReq, nil
	}

	// Never hand digest credentials to a host the user did not address (a redirect target).
	if !sameOrigin(httpReq.URL, finalReq.URL) {
		return resp, finalReq, nil
	}

	username, _ := domain.ResolveTemplate(req.Auth.DigestUsername, scopes)
	password, _ := domain.ResolveTemplate(req.Auth.DigestPassword, scopes)

	authHeader, ok := buildDigestFromChallenges(
		finalReq.Method, finalReq.URL.RequestURI(), username, password, payload, resp.Header.Values("WWW-Authenticate"))
	if !ok {
		return resp, finalReq, nil
	}

	_ = resp.Body.Close()

	retry := httpReq.Clone(httpReq.Context())
	retry.URL = finalReq.URL
	retry.Host = finalReq.Host
	if len(payload) > 0 {
		retry.Body = io.NopCloser(bytes.NewReader(payload))
		retry.ContentLength = int64(len(payload))
	}

	retry.Header.Set("Authorization", authHeader)

	resp, err = client.Do(retry)
	if err != nil {
		return nil, nil, describeSendError(err, req)
	}

	finalReq = retry
	if resp.Request != nil {
		finalReq = resp.Request
	}

	return resp, finalReq, nil
}

// resultContext carries the per-execution measurements that buildResult folds into the result.
type resultContext struct {
	waterfall   domain.TimingWaterfall
	hops        []domain.RedirectHop
	wireHeaders []domain.KeyValue
	bodyPreview string
	proxyUsed   string
}

// buildResult maps the response, body and measurements onto domain.ExecutionResult and caches
// the full body when the inline copy was truncated.
func (e *Executor) buildResult(resp *http.Response, finalReq *http.Request, read bodyRead, rc resultContext) domain.ExecutionResult {
	contentType := resp.Header.Get("Content-Type")
	shaped := shapeBody(contentType, read)

	headers := flattenHeaders(resp.Header)
	if read.partial != "" {
		headers = append(headers, domain.KeyValue{
			ID:      fmt.Sprintf("hdr-%d", len(headers)),
			Key:     partialBodyHeader,
			Value:   read.partial,
			Enabled: true,
		})
	}

	wireHeaders := rc.wireHeaders
	if len(wireHeaders) == 0 {
		wireHeaders = flattenHeaders(finalReq.Header)
	}

	result := domain.ExecutionResult{
		StatusCode:     resp.StatusCode,
		StatusText:     resp.Status,
		Protocol:       resp.Proto,
		ContentType:    contentType,
		Headers:        headers,
		Cookies:        responseCookies(resp),
		Body:           shaped.text,
		BodyTruncated:  shaped.truncated,
		SizeBytes:      int64(len(read.data)),
		IsBinary:       shaped.isBinary,
		BodyHexPreview: shaped.hex,
		Timing:         rc.waterfall,
		RedirectHops:   rc.hops,
		ProxyUsed:      rc.proxyUsed,
		WireAudit: domain.WireAudit{
			Method:      finalReq.Method,
			URL:         finalReq.URL.String(),
			Headers:     wireHeaders,
			BodyPreview: rc.bodyPreview,
		},
		ExecutedAt: e.uniqueNow(),
	}

	if shaped.full != nil {
		e.bodies.put(ResponseID(result), shaped.full)
	}

	if len(read.data) > 0 {
		e.rawBodies.put(ResponseID(result), read.data)
	}

	return result
}

// uniqueNow returns a strictly increasing UTC timestamp, so ExecutedAt can double as a response id.
func (e *Executor) uniqueNow() time.Time {
	e.clockMu.Lock()
	defer e.clockMu.Unlock()

	now := time.Now().UTC()
	if !now.After(e.lastExec) {
		now = e.lastExec.Add(time.Nanosecond)
	}

	e.lastExec = now

	return now
}
