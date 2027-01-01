package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/junit"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/keyring"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/workspaceinit"
	"github.com/Amir-Zouerami/TAPA/internal/commands"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ipc"
	"github.com/Amir-Zouerami/TAPA/internal/mcp"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
	"github.com/Amir-Zouerami/TAPA/internal/services"
	"github.com/Amir-Zouerami/TAPA/internal/wiring"
)

// ipcEndpoint says where a running desktop app listens. Tests replace it so they can never reach the
// copy of TAPA on the machine they run on.
var ipcEndpoint = func() (ipc.Endpoint, error) { return ipc.DefaultEndpoint("") }

func main() {
	os.Exit(run())
}

// run executes the CLI and returns the process exit code. Keeping os.Exit out of everything below
// main lets the deferred store close and service shutdown always run.
func run() int {
	if len(os.Args) < 2 {
		printUsage(nil)
		return commands.ExitUsage
	}

	ctx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	// The MCP server decides per call whether the desktop app or this process runs a command, so it
	// must not open the database up front.
	if os.Args[1] == "mcp" {
		return runMCPCmd(ctx, os.Args[2:])
	}

	svc, reg, closeLocal, err := openLocal(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "tapa-cli: failed to open store: %v\n", err)
		return commands.ExitError
	}

	defer closeLocal()

	cmdName := os.Args[1]
	switch cmdName {
	case "help", "-h", "--help":
		printUsage(reg)
		return commands.ExitOK
	case "send":
		return runSendCmd(ctx, svc, os.Args[2:])
	case "run":
		return runCollectionCmd(ctx, svc, os.Args[2:])
	case "collections":
		return runCollectionsCmd(ctx, svc, os.Args[2:])
	default:
		if _, ok := reg.Lookup(cmdName); ok {
			return runRegistryCmd(ctx, reg, cmdName, os.Args[2:])
		}

		printUsage(reg)

		return commands.ExitUsage
	}
}

// cliCommandNames returns every registry command exposed as `tapa <command> --json`.
func cliCommandNames(reg *commands.Registry) []string {
	cmds := reg.Commands()
	names := make([]string, 0, len(cmds))
	for _, c := range cmds {
		names = append(names, c.Name)
	}

	return names
}

func runRegistryCmd(ctx context.Context, reg *commands.Registry, name string, args []string) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	rawArgs := fs.String("args", "{}", "JSON object of command arguments")
	jsonFlag := fs.Bool("json", true, "Output JSON (default true)")
	clientFlag := fs.String("client", "cli", "Client label recorded in the agent audit log")
	if err := fs.Parse(args); err != nil {
		return commands.ExitUsage
	}

	var (
		res  any
		err  error
		code int
	)

	// Prefer the running desktop app over IPC so one process owns the database and emits live events.
	if ep, epErr := ipcEndpoint(); epErr == nil {
		if client, dialErr := ipc.DialDefault(ep); dialErr == nil {
			res, code, err = client.Call(ctx, *clientFlag, name, json.RawMessage(*rawArgs))
			if err != nil {
				fmt.Fprintf(os.Stderr, "error: %s\n", redact.ScrubText(err.Error()))
				return code
			}

			return writeRegistryOutput(res, *jsonFlag)
		}
	}

	res, err = reg.Execute(ctx, commands.CallContext{ClientName: *clientFlag}, name, json.RawMessage(*rawArgs))
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %s\n", redact.ScrubText(err.Error()))
		return commands.ExitCode(err)
	}

	return writeRegistryOutput(res, *jsonFlag)
}

func writeRegistryOutput(res any, pretty bool) int {
	if pretty {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		return commands.ExitOK
	}

	b, _ := json.Marshal(res)
	fmt.Println(string(b))

	return commands.ExitOK
}

// openLocal opens the user's workspace in this process and returns the services, the agent command
// registry on top of them, and a function that closes everything again.
func openLocal(ctx context.Context) (*services.Suite, *commands.Registry, func(), error) {
	secrets := keyring.NewStore()

	store, err := workspaceinit.OpenDefaultStore(ctx, secrets)
	if err != nil {
		return nil, nil, nil, err
	}

	executor := httpx.NewExecutor()
	svc := services.NewSuite(
		store, store, store,
		secrets,
		executor,
		scripting.NewGojaRunner().WithExecutor(executor),
		wiring.Adapters(),
	)
	reg := commands.NewRegistry(svc, commands.WithAuditStore(store))

	return svc, reg, func() {
		services.Shutdown(ctx, svc)
		_ = store.Close()
	}, nil
}

func runMCPCmd(ctx context.Context, args []string) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	clientFlag := fs.String("client", "mcp-stdio", "Client label recorded in the agent audit log")

	if err := fs.Parse(args); err != nil {
		return commands.ExitUsage
	}

	route := newRoutedExecutor(
		// Only describes the tools; every call goes to the app or to openLocal's registry.
		commands.NewRegistry(nil),
		ipcEndpoint,
		func(ctx context.Context) (*commands.Registry, func(), error) {
			_, reg, done, err := openLocal(ctx)

			return reg, done, err
		},
	)
	defer route.Close()

	srv := mcp.NewServer(route, *clientFlag)
	if err := srv.ServeStdio(ctx); err != nil && ctx.Err() == nil {
		fmt.Fprintf(os.Stderr, "tapa-cli mcp: %v\n", err)
		return commands.ExitError
	}

	return commands.ExitOK
}

func printUsage(reg *commands.Registry) {
	fmt.Println("tapa-cli: the TAPA command line and MCP server")
	fmt.Println("Usage:")
	fmt.Println("  tapa-cli send <METHOD> <URL> [--env <idOrName>] [-H \"Key: Val\"] [-d 'body'] [--json]")
	fmt.Println("  tapa-cli run <collectionIdOrName> [--env <idOrName>] [--data rows.csv|rows.json] [--json] [--junit path.xml]")
	fmt.Println("  tapa-cli collections [--json]")
	fmt.Println("  tapa-cli mcp [--client <name>]")
	fmt.Println("  tapa-cli <command> [--args '<json>'] [--json] [--client <name>]")
	fmt.Println("")
	fmt.Println("Exit codes: 0 ok · 1 error/failed assertions · 2 usage · 3 policy denied")

	if reg != nil {
		fmt.Println("")
		fmt.Println("Registry commands (also available as MCP tools):")
		for _, c := range reg.Commands() {
			fmt.Printf("  %-26s [%s] %s\n", c.Name, c.Scope, c.Description)
		}
	}
}

func resolveEnvID(ctx context.Context, svc *services.Suite, query string) string {
	if strings.TrimSpace(query) == "" {
		return ""
	}

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		return query
	}

	for _, e := range snap.Environments {
		if e.ID == query || strings.EqualFold(e.Name, query) {
			return e.ID
		}
	}

	return query
}

// parseInterspersed parses flags that may appear before or after positional arguments
// (the documented `tapa-cli send GET <url> --env x` form), which flag.FlagSet alone does not support.
func parseInterspersed(fs *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}

		args = fs.Args()
		if len(args) == 0 {
			return positional, nil
		}

		positional = append(positional, args[0])
		args = args[1:]
	}
}

type headerFlags []string

func (h *headerFlags) String() string { return strings.Join(*h, ", ") }
func (h *headerFlags) Set(val string) error {
	*h = append(*h, val)
	return nil
}

func runSendCmd(ctx context.Context, svc *services.Suite, args []string) int {
	fs := flag.NewFlagSet("send", flag.ExitOnError)
	envFlag := fs.String("env", "", "Environment name or ID")
	dataFlag := fs.String("d", "", "Request body payload")
	jsonFlag := fs.Bool("json", false, "Output JSON")
	var hdrs headerFlags
	fs.Var(&hdrs, "H", "Repeatable request header (Key: Value)")
	pos, _ := parseInterspersed(fs, args)
	if len(pos) < 2 {
		fmt.Fprintln(os.Stderr, "usage: tapa-cli send <METHOD> <URL> [--env name] [-H \"Key: Val\"] [-d 'body'] [--json]")
		return commands.ExitUsage
	}

	parsedHeaders := make([]domain.KeyValue, 0, len(hdrs))
	for i, raw := range hdrs {
		k, v, ok := strings.Cut(raw, ":")
		if !ok || strings.TrimSpace(k) == "" {
			fmt.Fprintf(os.Stderr, "invalid header %q (expected \"Key: Value\")\n", raw)
			return commands.ExitUsage
		}

		parsedHeaders = append(parsedHeaders, domain.KeyValue{
			ID:      fmt.Sprintf("cli-h-%d", i),
			Key:     strings.TrimSpace(k),
			Value:   strings.TrimSpace(v),
			Enabled: true,
		})
	}

	bodyFmt := domain.BodyNone
	if *dataFlag != "" {
		bodyFmt = domain.BodyJSON
		if !strings.HasPrefix(strings.TrimSpace(*dataFlag), "{") && !strings.HasPrefix(strings.TrimSpace(*dataFlag), "[") {
			bodyFmt = domain.BodyRaw
		}
	}

	req := domain.Request{
		ID:              domain.NewID("cli-"),
		Name:            "CLI Send",
		Method:          domain.HTTPMethod(strings.ToUpper(pos[0])),
		URL:             pos[1],
		Headers:         parsedHeaders,
		BodyFormat:      bodyFmt,
		Body:            *dataFlag,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
	}

	res, err := svc.ExecuteRequest(ctx, req, resolveEnvID(ctx, svc, *envFlag), uuid.NewString())
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return commands.ExitError
	}

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
		return commands.ExitOK
	}

	fmt.Printf("HTTP %d (%s) · %.1f ms · %d bytes\n%s\n", res.StatusCode, res.Protocol, res.Timing.TotalMs, res.SizeBytes, res.Body)

	return commands.ExitOK
}

func runCollectionCmd(ctx context.Context, svc *services.Suite, args []string) int {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	envFlag := fs.String("env", "", "Environment name or ID")
	jsonFlag := fs.Bool("json", false, "Output JSON")
	junitFlag := fs.String("junit", "", "Write JUnit XML report to file")
	dataFlag := fs.String("data", "", "CSV (header row) or JSON array file; the collection runs once per row")
	pos, _ := parseInterspersed(fs, args)
	if len(pos) < 1 {
		fmt.Fprintln(os.Stderr, "usage: tapa-cli run <collectionIdOrName> [--env name] [--data rows.csv|rows.json] [--json] [--junit path.xml]")
		return commands.ExitUsage
	}

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return commands.ExitError
	}

	var colID string
	for _, c := range snap.Collections {
		if c.ID == pos[0] || strings.EqualFold(c.Name, pos[0]) {
			colID = c.ID
			break
		}
	}

	if colID == "" {
		fmt.Fprintf(os.Stderr, "error: collection %q not found\n", pos[0])
		return commands.ExitError
	}

	var data string
	if *dataFlag != "" {
		raw, err := os.ReadFile(*dataFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: read data file: %v\n", err)
			return commands.ExitError
		}

		data = string(raw)
	}

	report, err := svc.RunCollectionWithData(ctx, colID, resolveEnvID(ctx, svc, *envFlag), "", data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return commands.ExitError
	}

	if *junitFlag != "" {
		if err := writeJUnitReport(*junitFlag, report); err != nil {
			fmt.Fprintf(os.Stderr, "failed writing junit xml: %v\n", err)
			return commands.ExitError
		}
	}

	if *jsonFlag {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(report)
	} else {
		fmt.Printf("Collection: %s · %d requests · %.1f ms · %d passed / %d failed\n",
			report.CollectionName, report.TotalRequests, report.DurationMs, report.PassedAssertions, report.FailedAssertions)
		for _, it := range report.Items {
			fmt.Printf("  %s[%s] %s -> %d (%.1f ms) [%d/%d assertions]\n",
				iterationPrefix(it.Iteration), it.Method, it.RequestName, it.StatusCode, it.DurationMs,
				it.PassedAssertions, it.PassedAssertions+it.FailedAssertions)
			printFailures(it)
		}
	}

	if report.FailedAssertions > 0 {
		return commands.ExitError
	}

	for _, it := range report.Items {
		if it.Error != "" {
			return commands.ExitError
		}
	}

	return commands.ExitOK
}

func runCollectionsCmd(ctx context.Context, svc *services.Suite, args []string) int {
	fs := flag.NewFlagSet("collections", flag.ExitOnError)
	jsonFlag := fs.Bool("json", false, "Output JSON")
	_ = fs.Parse(args)

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return commands.ExitError
	}

	if *jsonFlag {
		_ = json.NewEncoder(os.Stdout).Encode(snap.Collections)
		return commands.ExitOK
	}

	for _, c := range snap.Collections {
		fmt.Printf("- %s (%s)\n", c.Name, c.ID)
	}

	return commands.ExitOK
}

// iterationPrefix labels items of a data-driven run ("#2 "); plain runs have no prefix.
func iterationPrefix(iteration int) string {
	if iteration == 0 {
		return ""
	}

	return fmt.Sprintf("#%d ", iteration)
}

// printFailures lists the failed assertions under a request line, with the diff when there is one.
func printFailures(it domain.CollectionRunItem) {
	if it.Error != "" {
		fmt.Printf("      error: %s\n", it.Error)
	}

	for _, a := range it.Assertions {
		if a.Passed {
			continue
		}

		fmt.Printf("      FAIL %s: %s\n", a.Name, a.Error)

		if a.Diff != "" {
			for _, line := range strings.Split(a.Diff, "\n") {
				fmt.Printf("        %s\n", line)
			}
		}
	}
}

func writeJUnitReport(path string, report domain.CollectionRunReport) error {
	raw, err := junit.Render(report)
	if err != nil {
		return err
	}

	return os.WriteFile(path, raw, 0o600)
}
