package ipc

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrNotRunning indicates no running desktop IPC server was found at the configured paths.
var ErrNotRunning = errors.New("desktop app IPC server is not running")

// CallRequest is one newline-delimited RPC call from tapa-cli to the running desktop app.
type CallRequest struct {
	Token      string          `json:"token"`
	ClientName string          `json:"clientName"`
	Command    string          `json:"command"`
	Args       json.RawMessage `json:"args,omitempty"`
}

// CallResponse is returned by the desktop IPC server for each CallRequest.
type CallResponse struct {
	Result   any    `json:"result,omitempty"`
	Error    string `json:"error,omitempty"`
	ExitCode int    `json:"exitCode"`
}

// Endpoint describes where the IPC listener and its per-session token file live.
type Endpoint struct {
	Dir       string
	AddrFile  string
	TokenFile string
	Network   string
	Address   string
}

// DefaultDir returns the per-user runtime directory for TAPA's IPC socket and token.
func DefaultDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(base, "TAPA", "run"), nil
}

// DefaultEndpoint returns the standard IPC endpoint under dir (or DefaultDir if empty).
func DefaultEndpoint(dir string) (Endpoint, error) {
	if strings.TrimSpace(dir) == "" {
		var err error
		dir, err = DefaultDir()
		if err != nil {
			return Endpoint{}, err
		}
	}

	network := "unix"
	addr := filepath.Join(dir, "tapa.sock")
	if runtime.GOOS == "windows" {
		network = "tcp"
		addr = "127.0.0.1:0"
	}

	return Endpoint{
		Dir:       dir,
		AddrFile:  filepath.Join(dir, "ipc.addr"),
		TokenFile: filepath.Join(dir, "ipc.token"),
		Network:   network,
		Address:   addr,
	}, nil
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

func writePrivateFile(path, content string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tapa-ipc-*")
	if err != nil {
		return fmt.Errorf("create temp file in %s: %w", dir, err)
	}

	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}

	if runtime.GOOS != "windows" {
		if err := tmp.Chmod(0o600); err != nil {
			cleanup()
			return fmt.Errorf("chmod %s: %w", tmpPath, err)
		}
	}

	if _, err := tmp.WriteString(content); err != nil {
		cleanup()
		return fmt.Errorf("write %s: %w", tmpPath, err)
	}

	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close %s: %w", tmpPath, err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename %s to %s: %w", tmpPath, path, err)
	}

	return nil
}

func listenEndpoint(ep Endpoint) (net.Listener, string, error) {
	if err := os.MkdirAll(ep.Dir, 0o700); err != nil {
		return nil, "", fmt.Errorf("create ipc dir: %w", err)
	}

	if runtime.GOOS != "windows" {
		_ = os.Chmod(ep.Dir, 0o700)
		// Refuse to unlink a socket that another live TAPA instance is actively serving.
		if conn, dialErr := net.DialTimeout(ep.Network, ep.Address, 250*time.Millisecond); dialErr == nil {
			_ = conn.Close()
			return nil, "", fmt.Errorf("another TAPA instance is already listening on %s", ep.Address)
		}
		_ = os.Remove(ep.Address)
	}

	ln, err := net.Listen(ep.Network, ep.Address)
	if err != nil {
		return nil, "", fmt.Errorf("listen %s %s: %w", ep.Network, ep.Address, err)
	}

	if runtime.GOOS != "windows" {
		_ = os.Chmod(ep.Address, 0o600)
	}

	return ln, ln.Addr().String(), nil
}
