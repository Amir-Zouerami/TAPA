package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

// ExecuteRequest resolves scopes and inherited auth, runs the pre-request script, executes HTTP,
// runs post-response test assertions, and records bounded history for successful and failed sends.
func (s *ExecutionService) ExecuteRequest(
	ctx context.Context,
	req domain.Request,
	activeEnvID string,
	executionID string,
) (domain.ExecutionResult, error) {
	execCtx, _, release := s.inflight.begin(ctx, executionID)
	defer release()

	return s.runRequest(ctx, execCtx, req, activeEnvID)
}

// runRequest is the body of ExecuteRequest. execCtx carries cancellation; ctx is used for
// bookkeeping that must still work after a cancel (history).
func (s *core) runRequest(ctx, execCtx context.Context, req domain.Request, activeEnvID string) (domain.ExecutionResult, error) {
	return s.runRequestWithData(ctx, execCtx, req, activeEnvID, nil)
}

// runRequestWithData is runRequest with per-run variables (a data row) that outrank every scope.
func (s *core) runRequestWithData(ctx, execCtx context.Context, req domain.Request, activeEnvID string, data map[string]string) (domain.ExecutionResult, error) {
	return s.runRequestAttempt(ctx, execCtx, req, activeEnvID, data, 0)
}

func (s *core) runRequestAttempt(ctx, execCtx context.Context, req domain.Request, activeEnvID string, data map[string]string, maxRetries int) (domain.ExecutionResult, error) {
	prep, err := s.prepare(execCtx, req, activeEnvID, prepareOptions{local: data})
	if err != nil {
		return domain.ExecutionResult{}, err
	}

	preLogs, preUpdates, err := s.runPreRequestScript(execCtx, &prep)
	if err != nil {
		return domain.ExecutionResult{}, err
	}

	res, err := s.executor.Execute(execCtx, prep.req, prep.scopes)
	for attempt := 0; attempt < maxRetries && shouldRetryCollectionItem(prep.req.Method, res, err, execCtx.Err()); attempt++ {
		res, err = s.executor.Execute(execCtx, prep.req, prep.scopes)
	}
	if err != nil {
		s.recordHistory(ctx, req, prep, domain.ExecutionResult{StatusText: "Error: " + err.Error()})
		return domain.ExecutionResult{}, err
	}

	s.runTestScript(execCtx, &prep, &res, preLogs)
	mergeEnvUpdates(&res, preUpdates)
	s.recordHistory(ctx, req, prep, res)

	return res, nil
}

// runPreRequestScript runs the pre-request script. A failing script aborts the send: continuing
// would send the request without whatever the script was meant to set up (such as an auth token),
// and its partial variable updates are discarded.
func (s *core) runPreRequestScript(ctx context.Context, prep *preparedExecution) ([]string, map[string]string, error) {
	if prep.req.PreRequestScript == "" || s.scripts == nil {
		return nil, nil, nil
	}

	var (
		updates   map[string]string
		logs      []string
		scriptErr error
	)

	if mutating, ok := s.scripts.(ports.RequestMutatingScriptRunner); ok {
		var result ports.PreRequestResult

		result, scriptErr = mutating.RunPreRequestScript(ctx, prep.req.PreRequestScript, prep.req, scriptEnvView(prep.scopes))
		updates, logs = result.EnvUpdates, result.Logs

		if scriptErr == nil {
			// The script may have signed or rewritten the request; send that version.
			prep.req = result.Request
		}
	} else {
		updates, logs, scriptErr = s.scripts.RunPreRequest(ctx, prep.req.PreRequestScript, prep.req, scriptEnvView(prep.scopes))
	}

	if scriptErr != nil {
		return nil, nil, fmt.Errorf("pre-request script failed: %w", scriptErr)
	}

	for k, v := range updates {
		prep.scopes.Environment[k] = v
	}

	if len(updates) > 0 && prep.activeEnv != nil {
		if err := s.applyEnvUpdates(ctx, prep.activeEnv, updates); err != nil {
			logs = append(logs, "[env persist error] "+err.Error())
		}
	}

	return logs, updates, nil
}

// mergeEnvUpdates records the variables the pre-request script set in the result, so the UI knows the
// environment changed and refreshes it. Values the test script set afterwards win.
func mergeEnvUpdates(res *domain.ExecutionResult, pre map[string]string) {
	if len(pre) == 0 {
		return
	}

	if res.ScriptOutput.EnvUpdates == nil {
		res.ScriptOutput.EnvUpdates = make(map[string]string, len(pre))
	}

	for k, v := range pre {
		if _, overridden := res.ScriptOutput.EnvUpdates[k]; !overridden {
			res.ScriptOutput.EnvUpdates[k] = v
		}
	}
}

func (s *core) runTestScript(ctx context.Context, prep *preparedExecution, res *domain.ExecutionResult, preLogs []string) {
	if prep.req.TestScript == "" || s.scripts == nil {
		res.ScriptOutput.ConsoleLogs = append(preLogs, res.ScriptOutput.ConsoleLogs...)
		return
	}

	out := s.scripts.RunTestScript(ctx, prep.req.TestScript, *res, scriptEnvView(prep.scopes))
	out.ConsoleLogs = append(preLogs, out.ConsoleLogs...)

	if len(out.EnvUpdates) > 0 && prep.activeEnv != nil {
		if err := s.applyEnvUpdates(ctx, prep.activeEnv, out.EnvUpdates); err != nil {
			out.ConsoleLogs = append(out.ConsoleLogs, "[env persist error] "+err.Error())
		}
	}

	res.ScriptOutput = out
}

// scriptEnvView merges every variable tier into one read view, honouring precedence, so
// Tapa.env.get sees what {{variable}} would resolve to.
func scriptEnvView(scopes domain.VariableScope) map[string]string {
	view := make(map[string]string, len(scopes.Global)+len(scopes.Collection)+len(scopes.Environment)+len(scopes.Local))

	for _, tier := range []map[string]string{scopes.Global, scopes.Collection, scopes.Environment, scopes.Local} {
		for k, v := range tier {
			view[k] = v
		}
	}

	return view
}

// recordHistory persists a redacted, bounded snapshot of the run. Failures never break the send,
// but they are logged so a failing database is not invisible.
func (s *core) recordHistory(ctx context.Context, req domain.Request, prep preparedExecution, res domain.ExecutionResult) {
	cfg, err := s.cfg(ctx).GetSettings(ctx)
	if err != nil {
		cfg = domain.DefaultSettings()
	}

	snapshot := redactForHistory(req)

	snapshotBytes, err := json.Marshal(snapshot)
	if err != nil {
		slog.Warn("could not encode history snapshot", "error", err)
		return
	}

	entry := domain.HistoryEntry{
		ID:                 uuid.NewString(),
		RequestID:          req.ID,
		Method:             req.Method,
		URL:                snapshot.URL,
		ResolvedURL:        redactResolvedURL(res.WireAudit.URL, prep.req, prep.secrets),
		StatusCode:         res.StatusCode,
		ResponseStatusText: res.StatusText,
		DurationMs:         res.Timing.TotalMs,
		SizeBytes:          res.SizeBytes,
		RequestSnapshot:    string(snapshotBytes),
		Response:           historyResponse(res),
		ExecutedAt:         time.Now().UTC(),
	}

	if err := s.hist(ctx).RecordHistory(ctx, entry, cfg.MaxHistory); err != nil {
		slog.Warn("could not record request history", "error", err)
		return
	}

	s.emitChange(domain.TopicHistory, entry.ID, "recorded")
}

// applyEnvUpdates persists variables a script set on the active environment. Updates for an
// environment that was deleted meanwhile are dropped instead of resurrecting it.
func (s *core) applyEnvUpdates(ctx context.Context, env *domain.Environment, updates map[string]string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	envs, err := s.ws(ctx).ListEnvironments(ctx)
	if err != nil {
		return err
	}

	target, ok := findByID(envs, env.ID, func(e *domain.Environment) string { return e.ID })
	if !ok {
		return nil
	}

	target.Variables = cloneKVs(target.Variables)

	keys := make([]string, 0, len(updates))
	for k := range updates {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	for _, k := range keys {
		setEnvVariable(&target, k, updates[k])
	}

	_, err = s.saveEnvironmentLocked(ctx, target)

	return err
}

func setEnvVariable(env *domain.Environment, key, value string) {
	for i := range env.Variables {
		if env.Variables[i].Key == key {
			env.Variables[i].Value = value
			env.Variables[i].Enabled = true

			return
		}
	}

	env.Variables = append(env.Variables, domain.KeyValue{
		ID:      domain.NewID("v-"),
		Key:     key,
		Value:   value,
		Enabled: true,
	})
}

// RunTestScriptOnly runs a test script against a saved or previous response without sending an HTTP request.
func (s *ExecutionService) RunTestScriptOnly(ctx context.Context, script string, res domain.ExecutionResult, collectionID, environmentID string) (domain.ScriptOutput, error) {
	if s.scripts == nil {
		return domain.ScriptOutput{}, fmt.Errorf("script runner is not configured")
	}

	prep, err := s.prepare(ctx, domain.Request{CollectionID: collectionID}, environmentID, prepareOptions{})
	if err != nil {
		return domain.ScriptOutput{}, err
	}

	return s.scripts.RunTestScript(ctx, script, res, scriptEnvView(prep.scopes)), nil
}

// CancelExecution aborts an in-flight request, load test or collection run by its execution ID.
func (s *ExecutionService) CancelExecution(executionID string) bool {
	return s.inflight.cancel(executionID)
}

// RunCollection executes every request of a collection sequentially and returns a summary report.
func (s *ExecutionService) RunCollection(ctx context.Context, collectionID string, environmentID string) (domain.CollectionRunReport, error) {
	return s.RunCollectionWithID(ctx, collectionID, environmentID, "")
}

// RunCollectionWithID runs a collection like RunCollection, registered under runID so
// CancelExecution(runID) stops it between (and during) requests. Requests run folder by folder in
// tree order. An empty runID generates one.
func (s *ExecutionService) RunCollectionWithID(ctx context.Context, collectionID, environmentID, runID string) (domain.CollectionRunReport, error) {
	return s.runCollection(ctx, collectionID, environmentID, runID, nil)
}

// RunCollectionWithData runs the collection once per row of data (CSV with a header row, or a JSON
// array of objects). Each column becomes a variable, {{column}}, that outranks every other scope for
// that iteration. See ParseRunData for the accepted shapes and limits.
func (s *ExecutionService) RunCollectionWithData(ctx context.Context, collectionID, environmentID, runID, data string) (domain.CollectionRunReport, error) {
	rows, err := ParseRunData(data)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	return s.runCollection(ctx, collectionID, environmentID, runID, rows)
}

// runCollection runs the collection once, or once per data row when rows is non-empty.
func (s *core) runCollection(ctx context.Context, collectionID, environmentID, runID string, rows []map[string]string) (domain.CollectionRunReport, error) {
	cols, err := s.ws(ctx).ListCollections(ctx)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	col, ok := findByID(cols, collectionID, func(c *domain.Collection) string { return c.ID })
	if !ok {
		return domain.CollectionRunReport{}, fmt.Errorf("collection %q not found", collectionID)
	}

	reqs, err := s.ws(ctx).ListRequests(ctx)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	folders, err := s.ws(ctx).ListFolders(ctx)
	if err != nil {
		return domain.CollectionRunReport{}, err
	}

	runCtx, _, release := s.inflight.begin(ctx, runID)
	defer release()

	start := time.Now()
	report := domain.CollectionRunReport{
		CollectionID:   collectionID,
		CollectionName: col.Name,
		EnvironmentID:  environmentID,
		StartedAt:      start.UTC(),
		Items:          make([]domain.CollectionRunItem, 0),
	}

	ordered := orderRequestsForRun(collectionID, folders, reqs)

	iterations := rows
	if len(iterations) == 0 {
		iterations = []map[string]string{nil}
	} else {
		report.Iterations = len(rows)
	}

iterate:
	for i, data := range iterations {
		for _, r := range ordered {
			if runCtx.Err() != nil {
				report.Cancelled = true

				break iterate
			}

			report.TotalRequests++

			res, execErr := s.runRequestAttempt(ctx, runCtx, r, environmentID, data, maxSafeCollectionRetries)

			item := summarizeRunItem(r, res, execErr, &report)
			if report.Iterations > 0 {
				item.Iteration = i + 1
			}

			report.Items = append(report.Items, item)
		}
	}

	report.DurationMs = float64(time.Since(start).Microseconds()) / 1000.0

	return report, nil
}

const maxSafeCollectionRetries = 1

func shouldRetryCollectionItem(method domain.HTTPMethod, res domain.ExecutionResult, execErr error, ctxErr error) bool {
	if ctxErr != nil || !method.IsSafe() {
		return false
	}

	if execErr != nil {
		return !errors.Is(execErr, context.Canceled) && !errors.Is(execErr, context.DeadlineExceeded)
	}

	return res.StatusCode == 502 || res.StatusCode == 503 || res.StatusCode == 504
}

func summarizeRunItem(r domain.Request, res domain.ExecutionResult, execErr error, report *domain.CollectionRunReport) domain.CollectionRunItem {
	item := domain.CollectionRunItem{
		RequestID:   r.ID,
		RequestName: r.Name,
		Method:      r.Method,
		URL:         r.URL,
	}

	if execErr != nil {
		item.Error = execErr.Error()
		return item
	}

	item.StatusCode = res.StatusCode
	item.DurationMs = res.Timing.TotalMs
	item.Assertions = res.ScriptOutput.Assertions

	for _, a := range res.ScriptOutput.Assertions {
		if a.Passed {
			item.PassedAssertions++
			report.PassedAssertions++
		} else {
			item.FailedAssertions++
			report.FailedAssertions++
		}
	}

	return item
}

// orderRequestsForRun lists the collection's requests in tree order: root requests first, then each
// folder depth-first, siblings sorted by position. Items in folders whose parent chain is broken
// are appended last so nothing is silently skipped.
func orderRequestsForRun(collectionID string, folders []domain.Folder, reqs []domain.Request) []domain.Request {
	byParent := make(map[string][]domain.Folder)
	known := make(map[string]bool)

	for _, f := range folders {
		if f.CollectionID == collectionID {
			known[f.ID] = true
		}
	}

	for _, f := range folders {
		if f.CollectionID != collectionID {
			continue
		}

		parent := f.ParentID
		if !known[parent] {
			parent = ""
		}

		byParent[parent] = append(byParent[parent], f)
	}

	byFolder := make(map[string][]domain.Request)

	for _, r := range reqs {
		if r.CollectionID != collectionID {
			continue
		}

		folderID := r.FolderID
		if !known[folderID] {
			folderID = ""
		}

		byFolder[folderID] = append(byFolder[folderID], r)
	}

	var ordered []domain.Request

	var walk func(folderID string, visiting map[string]bool)

	walk = func(folderID string, visiting map[string]bool) {
		items := byFolder[folderID]
		sort.SliceStable(items, func(i, j int) bool { return items[i].Position < items[j].Position })
		ordered = append(ordered, items...)

		subs := byParent[folderID]
		sort.SliceStable(subs, func(i, j int) bool {
			if subs[i].Position != subs[j].Position {
				return subs[i].Position < subs[j].Position
			}

			return subs[i].Name < subs[j].Name
		})

		for _, sub := range subs {
			if visiting[sub.ID] {
				continue
			}

			visiting[sub.ID] = true
			walk(sub.ID, visiting)
		}
	}

	walk("", map[string]bool{})

	// Folders in a parent cycle never get reached from the root; run their requests last.
	reached := make(map[string]bool, len(ordered))
	for _, r := range ordered {
		reached[r.ID] = true
	}

	for _, r := range reqs {
		if r.CollectionID == collectionID && !reached[r.ID] {
			ordered = append(ordered, r)
		}
	}

	return ordered
}

// RunLoadTest runs concurrent virtual-user HTTP load against a request using resolved variable
// scopes. executionID can be passed to CancelExecution to stop the run.
func (s *ExecutionService) RunLoadTest(ctx context.Context, cfg domain.LoadTestConfig, executionID string) (domain.LoadTestReport, error) {
	execCtx, _, release := s.inflight.begin(ctx, executionID)
	defer release()

	prep, err := s.prepare(execCtx, cfg.Request, cfg.ActiveEnvID, prepareOptions{})
	if err != nil {
		return domain.LoadTestReport{}, err
	}

	var onProgress func(domain.LoadTestReport)
	if s.loadTestSink != nil {
		sink := s.loadTestSink
		onProgress = func(rep domain.LoadTestReport) {
			sink(domain.LoadTestProgressEvent{
				ExecutionID: executionID,
				Report:      rep,
			})
		}
	}

	return s.tools.RunLoadTestWithProgress(execCtx, s.executor, prep.req, prep.scopes, cfg, onProgress)
}

// ListLoadTestReports returns all saved load test reports for the workspace, newest first.
func (s *ExecutionService) ListLoadTestReports(ctx context.Context) ([]domain.SavedLoadTestReport, error) {
	store, ok := s.ws(ctx).(ports.LoadTestReportStore)
	if !ok {
		return []domain.SavedLoadTestReport{}, nil
	}

	return store.ListLoadTestReports(ctx)
}

// SaveLoadTestReport persists a named load test report with secrets scrubbed from its metadata.
func (s *ExecutionService) SaveLoadTestReport(ctx context.Context, saved domain.SavedLoadTestReport) (domain.SavedLoadTestReport, error) {
	store, ok := s.ws(ctx).(ports.LoadTestReportStore)
	if !ok {
		return domain.SavedLoadTestReport{}, fmt.Errorf("saved load test reports are not supported by this storage backend")
	}

	name := strings.TrimSpace(saved.Name)
	if name == "" {
		return domain.SavedLoadTestReport{}, fmt.Errorf("report name is required")
	}
	saved.Name = name
	saved.URL = redact.ScrubURL(saved.URL)
	saved.Config.Request = redactForHistory(saved.Config.Request)

	return store.SaveLoadTestReport(ctx, saved)
}

// DeleteLoadTestReport deletes a saved load test report by ID.
func (s *ExecutionService) DeleteLoadTestReport(ctx context.Context, id string) error {
	store, ok := s.ws(ctx).(ports.LoadTestReportStore)
	if !ok {
		return fmt.Errorf("saved load test reports are not supported by this storage backend")
	}

	return store.DeleteLoadTestReport(ctx, id)
}

// InspectTemplateVariables resolves {{var}} tokens in input for inline hover previews. Values that
// come from secret sources are flagged so the UI can mask them.
func (s *ExecutionService) InspectTemplateVariables(ctx context.Context, input, collectionID, environmentID string) ([]domain.ResolvedVariable, error) {
	prep, err := s.prepare(ctx, domain.Request{CollectionID: collectionID}, environmentID, prepareOptions{texts: []string{input}})
	if err != nil {
		return nil, err
	}

	return domain.InspectTemplateVariables(input, prep.scopes), nil
}

// GenerateCode renders a request as a code snippet (curl, fetch, axios, go, csharp, python, rust)
// with secrets filled in.
func (s *ExecutionService) GenerateCode(ctx context.Context, target string, req domain.Request, environmentID string) (string, error) {
	return s.GenerateCodeWithOptions(ctx, target, req, environmentID, false)
}

// GenerateCodeWithOptions is GenerateCode with an option to mask secret values (keychain secrets,
// vault references, secret variables) in the snippet so it is safe to share.
func (s *ExecutionService) GenerateCodeWithOptions(ctx context.Context, target string, req domain.Request, environmentID string, redactSecrets bool) (string, error) {
	prep, err := s.prepare(ctx, req, environmentID, prepareOptions{})
	if err != nil {
		return "", err
	}

	code, err := s.tools.GenerateCode(target, prep.req, prep.scopes)
	if err != nil {
		return "", err
	}

	if redactSecrets {
		code = maskSecretValues(code, prep.secrets)
	}

	return code, nil
}

// StartOAuth2PKCE runs an interactive Authorization Code + PKCE browser flow on 127.0.0.1,
// resolving {{variable}} templates (and the external secret references behind them) in the OAuth2
// endpoints and credentials. A client secret saved in the keychain arrives as the keychain
// placeholder and is recalled from the collection's shared auth.
func (s *ExecutionService) StartOAuth2PKCE(
	ctx context.Context,
	collectionID string,
	activeEnvID string,
	authURL string,
	tokenURL string,
	clientID string,
	clientSecret string,
	scope string,
) (string, error) {
	if clientSecret == domain.KeychainPlaceholder {
		recalled, err := s.vlt(ctx).fetch(ctx, "the OAuth2 client secret", authSecretKey(secretEntityCollection, collectionID, "oauth2Secret"))
		if err != nil {
			return "", err
		}

		clientSecret = recalled
	}

	prep, err := s.prepare(ctx, domain.Request{CollectionID: collectionID}, activeEnvID, prepareOptions{
		texts: []string{authURL, tokenURL, clientID, clientSecret, scope},
	})
	if err != nil {
		return "", err
	}

	resolve := func(text string) string {
		out, _ := domain.ResolveTemplate(text, prep.scopes)
		return out
	}

	var scopeList []string
	if resolvedScope := resolve(scope); strings.TrimSpace(resolvedScope) != "" {
		scopeList = strings.Fields(resolvedScope)
	}

	return s.tools.StartOAuth2PKCE(ctx, domain.OAuth2PKCEParams{
		AuthURL:      resolve(authURL),
		TokenURL:     resolve(tokenURL),
		ClientID:     resolve(clientID),
		ClientSecret: resolve(clientSecret),
		Scopes:       scopeList,
	})
}

// IntrospectGraphQL fetches and summarizes a GraphQL endpoint's __schema using active auth and variables.
func (s *ExecutionService) IntrospectGraphQL(
	ctx context.Context,
	req domain.Request,
	activeEnvID string,
) (domain.GraphQLSchemaSummary, error) {
	prep, err := s.prepare(ctx, req, activeEnvID, prepareOptions{})
	if err != nil {
		return domain.GraphQLSchemaSummary{}, err
	}

	return s.tools.IntrospectGraphQL(ctx, s.executor, prep.req, prep.scopes)
}

// FilterResponseJSON evaluates a jq expression on a JSON response body in Go.
func (s *ExecutionService) FilterResponseJSON(rawJSON string, queryExpr string) (string, error) {
	return s.tools.FilterJSON(rawJSON, queryExpr)
}

// FilterResponseJSONByExecution runs a jq expression against the complete body of a truncated response,
// identified by the execution time the result carried. The WebView only receives a capped body, so this
// is the only way to filter payloads larger than the inline limit. The full body is kept briefly in a
// bounded cache; once evicted the caller must re-send the request.
func (s *ExecutionService) FilterResponseJSONByExecution(executedAt time.Time, queryExpr string) (string, error) {
	filterer, ok := s.executor.(interface {
		FilterJSONByID(id, queryExpr string) (string, error)
	})
	if !ok {
		return "", fmt.Errorf("the active executor does not retain full response bodies")
	}

	out, err := filterer.FilterJSONByID(s.tools.ResponseID(domain.ExecutionResult{ExecutedAt: executedAt}), queryExpr)
	if errors.Is(err, domain.ErrBodyNotCached) {
		return "", fmt.Errorf("the full response body is no longer cached; send the request again to filter it")
	}

	return out, err
}

// SaveResponseToFile lets the user save the complete payload of a response, identified by the
// execution time its result carried, through a native "Save as" dialog. It returns the chosen
// path, or "" if the user cancelled. The payload is the last few responses held in memory; an
// older one must be re-sent first.
func (s *ExecutionService) SaveResponseToFile(ctx context.Context, executedAt time.Time, suggestedName string) (string, error) {
	if s.files == nil {
		return "", fmt.Errorf("saving files is not available in this environment")
	}

	source, ok := s.executor.(interface {
		RawBody(id string) ([]byte, error)
	})
	if !ok {
		return "", fmt.Errorf("the active executor does not retain response bodies")
	}

	data, err := source.RawBody(s.tools.ResponseID(domain.ExecutionResult{ExecutedAt: executedAt}))
	if err != nil {
		if errors.Is(err, domain.ErrBodyNotCached) {
			return "", fmt.Errorf("this response is no longer held in memory (or had no body); send the request again to save it")
		}

		return "", err
	}

	return s.files.SaveFile(ctx, suggestedName, data)
}

// SaveTextFile opens the host's native "Save as" dialog and writes UTF-8 text to the chosen file.
// Returns an empty path when the user cancels the dialog.
func (s *ExecutionService) SaveTextFile(ctx context.Context, suggestedName, content string) (string, error) {
	if s.files == nil {
		return "", fmt.Errorf("saving files is not available in this environment")
	}

	return s.files.SaveFile(ctx, suggestedName, []byte(content))
}

// PrettyFormatJSON indents a JSON string in Go.
func (s *ExecutionService) PrettyFormatJSON(raw string) (string, error) {
	return s.tools.PrettyFormatJSON(raw)
}
