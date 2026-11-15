package httpx

import (
	"container/list"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/quic-go/quic-go/http3"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// maxPooledTransports bounds distinct TLS/proxy configurations kept alive for connection reuse.
const maxPooledTransports = 16

// transportPool is an LRU of HTTP/1.1-2 transports keyed by TLS/proxy configuration, so
// consecutive requests (and load-test virtual users) reuse connections instead of re-handshaking.
type transportPool struct {
	mu    sync.Mutex
	order *list.List // front = most recently used; values are *pooledTransport
	byKey map[string]*list.Element
}

type pooledTransport struct {
	key       string
	transport *http.Transport
}

func newTransportPool() *transportPool {
	return &transportPool{order: list.New(), byKey: make(map[string]*list.Element)}
}

// get returns the pooled transport for req's TLS/proxy settings, creating it on first use.
func (p *transportPool) get(req domain.Request) (*http.Transport, error) {
	key := transportKey(req)

	p.mu.Lock()
	defer p.mu.Unlock()

	if el, ok := p.byKey[key]; ok {
		p.order.MoveToFront(el)
		return el.Value.(*pooledTransport).transport, nil
	}

	t, err := newTransport(req)
	if err != nil {
		return nil, err
	}

	p.byKey[key] = p.order.PushFront(&pooledTransport{key: key, transport: t})

	for p.order.Len() > maxPooledTransports {
		oldest := p.order.Back()
		entry := oldest.Value.(*pooledTransport)

		// Requests still using the evicted transport keep working; only idle sockets are dropped.
		entry.transport.CloseIdleConnections()
		delete(p.byKey, entry.key)
		p.order.Remove(oldest)
	}

	return t, nil
}

func (p *transportPool) closeAll() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for el := p.order.Front(); el != nil; el = el.Next() {
		el.Value.(*pooledTransport).transport.CloseIdleConnections()
	}

	p.order.Init()
	p.byKey = make(map[string]*list.Element)
}

// transportKey identifies a TLS/proxy configuration. Cert files are stamped so a rewritten
// certificate gets a fresh transport.
func transportKey(req domain.Request) string {
	return strings.Join([]string{
		fmt.Sprint(req.VerifySSL), strings.TrimSpace(req.ProxyURL),
		fmt.Sprint(req.ProxyOff), strings.TrimSpace(req.ProxyBypass),
		req.CACertPath, fileStamp(req.CACertPath),
		req.ClientCertPath, fileStamp(req.ClientCertPath),
		req.ClientKeyPath, fileStamp(req.ClientKeyPath),
	}, "\x00")
}

func fileStamp(path string) string {
	if path == "" {
		return ""
	}

	info, err := os.Stat(path)
	if err != nil {
		return "missing"
	}

	return fmt.Sprintf("%d-%d", info.ModTime().UnixNano(), info.Size())
}

// buildTLSConfig applies the per-request verification toggle, custom CA pool, and mTLS client certificate.
func buildTLSConfig(req domain.Request) (*tls.Config, error) {
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: !req.VerifySSL, // #nosec G402 -- explicit user toggle per request
	}

	if req.CACertPath != "" {
		caPEM, err := os.ReadFile(req.CACertPath)
		if err != nil {
			return nil, fmt.Errorf("read CA cert: %w", err)
		}

		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(caPEM) {
			return nil, fmt.Errorf("CA cert %q contains no valid PEM certificates", req.CACertPath)
		}

		tlsCfg.RootCAs = pool
	}

	if (req.ClientCertPath == "") != (req.ClientKeyPath == "") {
		return nil, fmt.Errorf("mTLS needs both a client certificate and a client key")
	}

	if req.ClientCertPath != "" {
		cert, err := tls.LoadX509KeyPair(req.ClientCertPath, req.ClientKeyPath)
		if err != nil {
			return nil, fmt.Errorf("load client cert: %w", err)
		}

		tlsCfg.Certificates = []tls.Certificate{cert}
	}

	return tlsCfg, nil
}

// parseProxyURL validates a user-supplied proxy URL; errors never echo embedded credentials.
func parseProxyURL(raw string) (*url.URL, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy URL (unparseable)")
	}

	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "socks5", "socks5h":
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q (use http, https or socks5)", parsed.Scheme)
	}

	if parsed.Host == "" {
		return nil, fmt.Errorf("invalid proxy URL: missing host")
	}

	return parsed, nil
}

// newHTTP3Transport creates a per-request HTTP/3 transport (QUIC connections are not pooled).
func newHTTP3Transport(req domain.Request) (*http3.Transport, error) {
	tlsCfg, err := buildTLSConfig(req)
	if err != nil {
		return nil, err
	}

	return &http3.Transport{TLSClientConfig: tlsCfg, DisableCompression: true}, nil
}

// newTransport builds the HTTP/1.1-2 transport; the executor pools it per TLS/proxy configuration.
func newTransport(req domain.Request) (*http.Transport, error) {
	tlsCfg, err := buildTLSConfig(req)
	if err != nil {
		return nil, err
	}

	proxyFn, err := proxyFor(req)
	if err != nil {
		return nil, err
	}

	return &http.Transport{
		TLSClientConfig:     tlsCfg,
		Proxy:               transportProxy(proxyFn),
		ForceAttemptHTTP2:   true,
		DisableCompression:  true, // responses are decoded explicitly to support every codec and measure timing
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}, nil
}
