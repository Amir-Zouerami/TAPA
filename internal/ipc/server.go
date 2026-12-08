package ipc

import (
	"bufio"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// Server accepts authenticated local IPC connections and executes commands inside the desktop
// process so a single process owns the database and emits live UI events.
type Server struct {
	ep       Endpoint
	token    string
	listener net.Listener
	registry *commands.Registry
	sessions *agents.SessionTracker
	wg       sync.WaitGroup
	closed   chan struct{}
	once     sync.Once
}

// Start binds the IPC listener, writes the private address and token files, and begins serving.
func Start(ctx context.Context, ep Endpoint, registry *commands.Registry, sessions *agents.SessionTracker) (*Server, error) {
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	ln, actualAddr, err := listenEndpoint(ep)
	if err != nil {
		return nil, err
	}

	if err := writePrivateFile(ep.TokenFile, token); err != nil {
		_ = ln.Close()
		return nil, err
	}

	if err := writePrivateFile(ep.AddrFile, actualAddr); err != nil {
		_ = ln.Close()
		_ = os.Remove(ep.TokenFile)
		return nil, err
	}

	s := &Server{
		ep:       ep,
		token:    token,
		listener: ln,
		registry: registry,
		sessions: sessions,
		closed:   make(chan struct{}),
	}

	s.wg.Add(1)
	go s.acceptLoop(ctx)

	return s, nil
}

// Address returns the bound socket path or loopback host:port.
func (s *Server) Address() string { return s.listener.Addr().String() }

// Token returns the per-session bearer token required for IPC calls.
func (s *Server) Token() string { return s.token }

// Close stops accepting new connections, removes runtime files, and waits for active handlers.
func (s *Server) Close() error {
	var err error
	s.once.Do(func() {
		close(s.closed)
		err = s.listener.Close()
		if s.sessions != nil {
			s.sessions.DisconnectAll()
		}
		s.wg.Wait()
		_ = os.Remove(s.ep.TokenFile)
		_ = os.Remove(s.ep.AddrFile)
		if s.ep.Network == "unix" {
			_ = os.Remove(s.ep.Address)
		}
	})

	return err
}

func (s *Server) acceptLoop(ctx context.Context) {
	defer s.wg.Done()

	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.closed:
				return
			default:
			}

			if errors.Is(err, net.ErrClosed) {
				return
			}

			continue
		}

		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.serveConn(ctx, c)
		}(conn)
	}
}

func (s *Server) serveConn(parentCtx context.Context, conn net.Conn) {
	connCtx, cancel := context.WithCancel(parentCtx)
	defer func() {
		cancel()
		_ = conn.Close()
	}()

	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(conn)

	var sessionID string
	defer func() {
		if sessionID != "" && s.sessions != nil {
			s.sessions.Unregister(sessionID)
		}
	}()

	// Read lines concurrently so a client disconnect (EOF or error) cancels any in-flight command immediately.
	lines := make(chan string)
	go func() {
		defer func() {
			cancel()
			close(lines)
		}()
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			select {
			case lines <- line:
			case <-connCtx.Done():
				return
			}
		}
	}()

	for line := range lines {

		var req CallRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(CallResponse{Error: "invalid IPC request JSON", ExitCode: commands.ExitUsage})
			if sessionID == "" {
				return
			}
			continue
		}

		if subtle.ConstantTimeCompare([]byte(req.Token), []byte(s.token)) != 1 {
			_ = enc.Encode(CallResponse{Error: "unauthorized IPC token", ExitCode: commands.ExitPolicy})
			return
		}

		if sessionID == "" && s.sessions != nil {
			sessionID = s.sessions.Register(req.ClientName, "ipc", func() {
				cancel()
				_ = conn.Close()
			})
		} else if s.sessions != nil {
			s.sessions.Touch(sessionID)
		}

		result, err := s.registry.Execute(connCtx, commands.CallContext{ClientName: req.ClientName}, req.Command, req.Args)
		if err != nil {
			_ = enc.Encode(CallResponse{Error: redact.ScrubText(err.Error()), ExitCode: commands.ExitCode(err)})
			continue
		}

		_ = enc.Encode(CallResponse{Result: result, ExitCode: commands.ExitOK})
	}
}
