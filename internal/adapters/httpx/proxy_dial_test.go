package httpx

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/url"
	"strings"
	"testing"
)

func TestDialThroughProxy_Direct(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		_, _ = io.WriteString(conn, "pong")
	}()

	conn, err := DialThroughProxy(context.Background(), nil, "tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("DialThroughProxy direct: %v", err)
	}
	defer conn.Close()

	got, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "pong" {
		t.Fatalf("got %q, want pong", string(got))
	}
}

func TestDialThroughProxy_HTTPConnectWithAuth(t *testing.T) {
	var seenRequestLine string
	var seenAuth string

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		br := bufio.NewReader(conn)
		reqLine, _ := br.ReadString('\n')
		seenRequestLine = strings.TrimSpace(reqLine)
		for {
			line, err := br.ReadString('\n')
			if err != nil || strings.TrimSpace(line) == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(line), "proxy-authorization:") {
				seenAuth = strings.TrimSpace(line)
			}
		}

		_, _ = io.WriteString(conn, "HTTP/1.1 200 Connection Established\r\n\r\ntunnel-ok")
	}()

	pURL, err := url.Parse("http://alice:secret@" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	conn, err := DialThroughProxy(context.Background(), pURL, "tcp", "example.com:1883")
	if err != nil {
		t.Fatalf("DialThroughProxy CONNECT: %v", err)
	}
	defer conn.Close()

	buf := make([]byte, len("tunnel-ok"))
	if _, err := io.ReadFull(conn, buf); err != nil {
		t.Fatalf("read tunneled data: %v", err)
	}
	if string(buf) != "tunnel-ok" {
		t.Fatalf("got %q, want tunnel-ok", string(buf))
	}
	if seenRequestLine != "CONNECT example.com:1883 HTTP/1.1" {
		t.Fatalf("unexpected CONNECT line: %q", seenRequestLine)
	}
	if !strings.Contains(seenAuth, "Basic ") {
		t.Fatalf("expected Basic Proxy-Authorization header, got %q", seenAuth)
	}
}
