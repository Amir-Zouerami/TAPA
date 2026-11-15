package httpx

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

const proxyDialTimeout = 10 * time.Second

// bufferedConn wraps a net.Conn so bytes already read into a bufio.Reader during the HTTP CONNECT
// handshake are not lost when handing the connection back to the caller.
type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (b *bufferedConn) Read(p []byte) (int, error) {
	return b.r.Read(p)
}

// DialThroughProxy opens a TCP connection to addr through proxyURL (HTTP/HTTPS CONNECT or SOCKS5).
// A nil proxyURL dials directly.
func DialThroughProxy(ctx context.Context, proxyURL *url.URL, network, addr string) (net.Conn, error) {
	dialer := &net.Dialer{Timeout: proxyDialTimeout}
	if proxyURL == nil {
		return dialer.DialContext(ctx, network, addr)
	}

	switch strings.ToLower(proxyURL.Scheme) {
	case "http", "https":
		return dialHTTPConnect(ctx, dialer, proxyURL, addr)
	case "socks5", "socks5h":
		sd, err := proxy.FromURL(proxyURL, dialer)
		if err != nil {
			return nil, fmt.Errorf("invalid SOCKS5 proxy %q: %w", proxyURL.Redacted(), err)
		}

		if cd, ok := sd.(proxy.ContextDialer); ok {
			return cd.DialContext(ctx, network, addr)
		}

		return sd.Dial(network, addr)
	default:
		return nil, fmt.Errorf("unsupported proxy scheme %q for %s", proxyURL.Scheme, addr)
	}
}

func dialHTTPConnect(ctx context.Context, dialer *net.Dialer, proxyURL *url.URL, addr string) (net.Conn, error) {
	proxyAddr := proxyURL.Host
	if proxyURL.Port() == "" {
		if strings.EqualFold(proxyURL.Scheme, "https") {
			proxyAddr = net.JoinHostPort(proxyURL.Hostname(), "443")
		} else {
			proxyAddr = net.JoinHostPort(proxyURL.Hostname(), "80")
		}
	}

	var conn net.Conn
	var err error
	if strings.EqualFold(proxyURL.Scheme, "https") {
		tlsDialer := &tls.Dialer{NetDialer: dialer}
		conn, err = tlsDialer.DialContext(ctx, "tcp", proxyAddr)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", proxyAddr)
	}
	if err != nil {
		return nil, fmt.Errorf("connect to proxy %s: %w", proxyURL.Redacted(), err)
	}

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
		defer func() { _ = conn.SetDeadline(time.Time{}) }()
	}

	req := &http.Request{
		Method: http.MethodConnect,
		URL:    &url.URL{Opaque: addr},
		Host:   addr,
		Header: make(http.Header),
	}
	if proxyURL.User != nil {
		user := proxyURL.User.Username()
		pass, _ := proxyURL.User.Password()
		token := base64.StdEncoding.EncodeToString([]byte(user + ":" + pass))
		req.Header.Set("Proxy-Authorization", "Basic "+token)
	}

	if err := req.Write(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("proxy CONNECT write: %w", err)
	}

	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, req)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("proxy CONNECT response: %w", err)
	}
	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		_ = conn.Close()
		return nil, fmt.Errorf("proxy CONNECT rejected with %s", resp.Status)
	}

	if br.Buffered() > 0 {
		return &bufferedConn{Conn: conn, r: br}, nil
	}

	return conn, nil
}
