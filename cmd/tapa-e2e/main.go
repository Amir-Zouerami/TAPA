// Command tapa-e2e runs the real TAPA Go backend over HTTP so Playwright can drive the built
// frontend against live services, SQLite, script execution, change events, and the real MCP server.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/assetpolicy"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/agents"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/events"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

const e2eMCPToken = "e2e-mcp-bearer-token-9f8e7d6c5b4a"

type memSecrets struct {
	mu   sync.RWMutex
	data map[string]string
}

func newMemSecrets() *memSecrets { return &memSecrets{data: make(map[string]string)} }
func (m *memSecrets) GetSecret(_ context.Context, k string) (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.data[k]
	if !ok {
		return "", ports.ErrSecretNotFound
	}
	return v, nil
}
func (m *memSecrets) SetSecret(_ context.Context, k, v string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[k] = v
	return nil
}
func (m *memSecrets) DeleteSecret(_ context.Context, k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.data, k)
	return nil
}

var (
	callByIDRe = regexp.MustCompile(`export function (\w+)\([^)]*\)[^{]*\{\s*return \$Call\.ByID\((\d+)`)
	ctxType    = reflect.TypeOf((*context.Context)(nil)).Elem()
	errType    = reflect.TypeOf((*error)(nil)).Elem()
)

func loadBindingIDs(bindingsDir string) (map[int]string, error) {
	entries, err := filepath.Glob(filepath.Join(bindingsDir, "*service.ts"))
	if err != nil {
		return nil, err
	}
	ids := make(map[int]string)
	for _, path := range entries {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		for _, m := range callByIDRe.FindAllStringSubmatch(string(raw), -1) {
			id, err := strconv.Atoi(m[2])
			if err != nil {
				continue
			}
			ids[id] = m[1]
		}
	}
	if len(ids) == 0 {
		return nil, fmt.Errorf("no binding IDs found in %s", bindingsDir)
	}
	return ids, nil
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = ln.Close() }()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

type sseHub struct {
	mu      sync.Mutex
	clients map[chan []byte]struct{}
}

func newSSEHub() *sseHub {
	return &sseHub{clients: make(map[chan []byte]struct{})}
}

func (h *sseHub) broadcast(ev domain.ChangeEvent) {
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- b:
		default:
		}
	}
}

func (h *sseHub) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	ch := make(chan []byte, 32)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, ch)
		h.mu.Unlock()
	}()
	fmt.Fprintf(w, ": ready\n\n")
	flusher.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

type runtimePayload struct {
	Args struct {
		MethodID   int               `json:"methodID"`
		MethodName string            `json:"methodName"`
		Args       []json.RawMessage `json:"args"`
	} `json:"args"`
}

func invokeMethod(ctx context.Context, target reflect.Value, methodName string, rawArgs []json.RawMessage) (any, error) {
	m := target.MethodByName(methodName)
	if !m.IsValid() {
		return nil, fmt.Errorf("unknown method %q", methodName)
	}
	mt := m.Type()
	in := make([]reflect.Value, 0, mt.NumIn())
	argIdx := 0
	for i := 0; i < mt.NumIn(); i++ {
		pt := mt.In(i)
		if i == 0 && pt.Implements(ctxType) {
			in = append(in, reflect.ValueOf(ctx))
			continue
		}
		v := reflect.New(pt)
		if argIdx < len(rawArgs) && len(rawArgs[argIdx]) > 0 {
			if err := json.Unmarshal(rawArgs[argIdx], v.Interface()); err != nil {
				return nil, fmt.Errorf("decode arg %d for %s: %w", argIdx, methodName, err)
			}
		}
		in = append(in, v.Elem())
		argIdx++
	}
	out := m.Call(in)
	if len(out) == 0 {
		return nil, nil
	}
	if mt.Out(len(out) - 1).Implements(errType) {
		errVal := out[len(out)-1]
		if !errVal.IsNil() {
			return nil, errVal.Interface().(error)
		}
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out[0].Interface(), nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	repoRoot, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	distDir := filepath.Join(repoRoot, "frontend", "dist")
	bindingsDir := filepath.Join(repoRoot, "frontend", "bindings", "github.com", "Amir-Zouerami", "TAPA", "internal", "services")
	methodIDs, err := loadBindingIDs(bindingsDir)
	if err != nil {
		log.Fatalf("load bindings: %v", err)
	}

	tmpDir, err := os.MkdirTemp("", "tapa-e2e-*")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	store, err := sqlite.Open(ctx, filepath.Join(tmpDir, "e2e.sqlite"))
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = store.Close() }()

	mcpPort, err := freePort()
	if err != nil {
		log.Fatal(err)
	}

	secrets := newMemSecrets()
	_ = secrets.SetSecret(ctx, domain.AgentHTTPTokenSecretKey, e2eMCPToken)

	// Enable read/edit/execute and the real loopback streamable-HTTP MCP server.
	cfg, _ := store.GetSettings(ctx)
	cfg.Agent = domain.AgentSettings{
		Enabled:      true,
		AllowRead:    true,
		AllowEdit:    true,
		AllowExecute: true,
		AllowSecrets: false,
		HTTPEnabled:  true,
		HTTPPort:     mcpPort,
	}
	_, _ = store.SaveSettings(ctx, cfg)

	exec := httpx.NewExecutor()
	scripts := scripting.NewGojaRunner().WithExecutor(exec)
	bus := events.NewBus()
	sessions := agents.NewSessionTracker(bus)
	svc := services.NewSuite(store, store, store, secrets, exec, scripts, wiring.Adapters())
	services.AttachEventBus(svc, bus)
	services.AttachSessionLister(svc, sessions)
	defer services.Shutdown(ctx, svc)

	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))
	httpMCP := mcp.NewHTTPManager(mcp.NewServer(reg, "http-mcp"), sessions)
	defer httpMCP.Close()

	cfg.Agent.HTTPToken = services.ResolveAgentHTTPToken(ctx, svc)
	if err := httpMCP.Apply(cfg.Agent); err != nil {
		log.Fatalf("start http mcp: %v", err)
	}

	hub := newSSEHub()
	ch, unsub := bus.Subscribe()
	defer unsub()
	go func() {
		for ev := range ch {
			if ev.Topic == domain.TopicSettings {
				if latest, err := svc.GetSettings(ctx); err == nil {
					latest.Agent.HTTPToken = services.ResolveAgentHTTPToken(ctx, svc)
					if err := httpMCP.Apply(latest.Agent); err != nil {
						log.Printf("reconcile http mcp: %v", err)
					}
					if !latest.Agent.Enabled {
						sessions.DisconnectAll()
					}
				}
			}
			hub.broadcast(ev)
		}
	}()

	// Local target HTTP server for E2E request execution verification.
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"greeting":"hello-e2e"}`))
	}))
	defer target.Close()

	svcVal := reflect.ValueOf(svc)
	mcpURL := fmt.Sprintf("http://127.0.0.1:%d/mcp", mcpPort)

	mux := http.NewServeMux()
	mux.HandleFunc("/__e2e/events", hub.serve)
	mux.HandleFunc("/__e2e/info", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"testServerUrl": target.URL,
			"mcpUrl":        mcpURL,
			"mcpToken":      e2eMCPToken,
		})
	})
	mux.HandleFunc("/wails/runtime", func(w http.ResponseWriter, r *http.Request) {
		var p runtimePayload
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		name := p.Args.MethodName
		if name == "" {
			name = methodIDs[p.Args.MethodID]
		} else if idx := strings.LastIndex(name, "."); idx >= 0 {
			name = name[idx+1:]
		}
		res, err := invokeMethod(r.Context(), svcVal, name, p.Args.Args)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = w.Write([]byte(err.Error()))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(res)
	})

	fileSrv := http.FileServer(http.Dir(distDir))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		clean := filepath.Clean(r.URL.Path)
		full := filepath.Join(distDir, clean)
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			fileSrv.ServeHTTP(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(distDir, "index.html"))
	})

	addr := os.Getenv("TAPA_E2E_ADDR")
	if addr == "" {
		addr = "127.0.0.1:18899"
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	srv := &http.Server{Handler: assetpolicy.Middleware(mux)}
	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()
	log.Printf("tapa-e2e listening on http://%s (target=%s, mcp=%s)", addr, target.URL, mcpURL)
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
