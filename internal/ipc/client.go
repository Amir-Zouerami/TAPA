package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/commands"
)

// Client sends registry commands to a running desktop app over its local IPC endpoint.
type Client struct {
	ep    Endpoint
	addr  string
	token string
}

// DialDefault checks whether a desktop app IPC server is running at ep and returns a client for it.
// Returns ErrNotRunning when no live instance is reachable.
func DialDefault(ep Endpoint) (*Client, error) {
	rawToken, err := os.ReadFile(ep.TokenFile)
	if err != nil {
		return nil, ErrNotRunning
	}

	rawAddr, err := os.ReadFile(ep.AddrFile)
	if err != nil {
		return nil, ErrNotRunning
	}

	addr := strings.TrimSpace(string(rawAddr))
	token := strings.TrimSpace(string(rawToken))
	if addr == "" || token == "" {
		return nil, ErrNotRunning
	}

	// Quick probe so CLI falls back immediately if stale runtime files remain after a crash.
	conn, err := net.DialTimeout(ep.Network, addr, 500*time.Millisecond)
	if err != nil {
		return nil, ErrNotRunning
	}
	_ = conn.Close()

	return &Client{ep: ep, addr: addr, token: token}, nil
}

// Call executes one registry command inside the running desktop app process.
func (c *Client) Call(ctx context.Context, clientName, command string, rawArgs json.RawMessage) (any, int, error) {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, c.ep.Network, c.addr)
	if err != nil {
		return nil, commands.ExitError, fmt.Errorf("connect to desktop IPC: %w", err)
	}
	defer func() { _ = conn.Close() }()

	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}

	req := CallRequest{
		Token:      c.token,
		ClientName: clientName,
		Command:    command,
		Args:       rawArgs,
	}

	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return nil, commands.ExitError, fmt.Errorf("send IPC request: %w", err)
	}

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	if !scanner.Scan() {
		if scanErr := scanner.Err(); scanErr != nil {
			return nil, commands.ExitError, fmt.Errorf("read IPC response: %w", scanErr)
		}

		return nil, commands.ExitError, fmt.Errorf("desktop IPC closed connection")
	}

	var resp CallResponse
	if err := json.Unmarshal(scanner.Bytes(), &resp); err != nil {
		return nil, commands.ExitError, fmt.Errorf("decode IPC response: %w", err)
	}

	if resp.Error != "" {
		return nil, resp.ExitCode, fmt.Errorf("%s", resp.Error)
	}

	return resp.Result, resp.ExitCode, nil
}
