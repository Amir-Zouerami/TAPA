package commands

import (
	"context"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/redact"
)

type loadTestRunInput struct {
	workspaceArg
	RequestID         string                     `json:"requestId" jsonschema:"Saved request ID to stress test"`
	EnvironmentID     string                     `json:"environmentId,omitempty" jsonschema:"Optional environment ID"`
	VirtualUsers      int                        `json:"virtualUsers,omitempty" jsonschema:"Concurrent virtual users (default 5, max 200)"`
	DurationSec       int                        `json:"durationSec,omitempty" jsonschema:"Test duration in seconds (default 5, max 300)"`
	Iterations        int                        `json:"iterations,omitempty" jsonschema:"Total request iterations (overrides durationSec when > 0)"`
	RampUpSec         int                        `json:"rampUpSec,omitempty" jsonschema:"Seconds to ramp virtual users from 1 to target"`
	WarmupSec         int                        `json:"warmupSec,omitempty" jsonschema:"Warmup seconds excluded from final metrics"`
	ThinkTimeMs       int                        `json:"thinkTimeMs,omitempty" jsonschema:"Delay between requests per VU in milliseconds"`
	ThinkTimeJitterMs int                        `json:"thinkTimeJitterMs,omitempty" jsonschema:"Additional random jitter up to this many ms"`
	MaxRPS            float64                    `json:"maxRps,omitempty" jsonschema:"Optional shared RPS cap across all virtual users"`
	Thresholds        *domain.LoadTestThresholds `json:"thresholds,omitempty" jsonschema:"Optional pass/fail SLA thresholds"`
	SaveAs            string                     `json:"saveAs,omitempty" jsonschema:"Optional custom name to persist the finished report"`
}

type loadTestRunOutput struct {
	Report domain.LoadTestReport       `json:"report"`
	Saved  *domain.SavedLoadTestReport `json:"saved,omitempty"`
}

type loadTestSaveInput struct {
	workspaceArg
	ID          string                `json:"id,omitempty" jsonschema:"Optional existing report ID to update/rename"`
	Name        string                `json:"name" jsonschema:"Custom name for the saved load test report"`
	RequestID   string                `json:"requestId,omitempty" jsonschema:"Optional request ID"`
	RequestName string                `json:"requestName,omitempty" jsonschema:"Optional request display name"`
	Method      domain.HTTPMethod     `json:"method,omitempty" jsonschema:"Optional HTTP method"`
	URL         string                `json:"url,omitempty" jsonschema:"Optional target URL"`
	Config      domain.LoadTestConfig `json:"config" jsonschema:"Load test configuration"`
	Report      domain.LoadTestReport `json:"report" jsonschema:"Load test report"`
}

func scrubLoadTestReport(rep *domain.LoadTestReport) {
	for k, v := range rep.ErrorPayloads {
		rep.ErrorPayloads[k] = redact.ScrubText(v)
	}
	for i := range rep.SampleErrors {
		rep.SampleErrors[i] = redact.ScrubText(rep.SampleErrors[i])
	}
}

func loadtestCommands() []Command {
	return []Command{
		Define("loadtest_run",
			"Run a concurrent HTTP load test against a saved request and optionally save the report under a custom name.",
			`{"requestId":"req-123","virtualUsers":10,"durationSec":5,"saveAs":"baseline-v1"}`, domain.AgentScopeExecute,
			func(ctx context.Context, r *Registry, _ CallContext, in loadTestRunInput) (loadTestRunOutput, error) {
				reqID := strings.TrimSpace(in.RequestID)
				if reqID == "" {
					return loadTestRunOutput{}, usageErrorf("requestId is required; call requests_list first")
				}

				snap, err := r.svc.GetWorkspaceSnapshot(ctx)
				if err != nil {
					return loadTestRunOutput{}, err
				}

				var target *domain.Request
				for i := range snap.Requests {
					if snap.Requests[i].ID == reqID {
						target = &snap.Requests[i]
						break
					}
				}
				if target == nil {
					return loadTestRunOutput{}, usageErrorf("request %q not found; call requests_list first", reqID)
				}

				cfg := domain.LoadTestConfig{
					Request:           *target,
					ActiveEnvID:       in.EnvironmentID,
					VirtualUsers:      in.VirtualUsers,
					DurationSec:       in.DurationSec,
					Iterations:        in.Iterations,
					RampUpSec:         in.RampUpSec,
					WarmupSec:         in.WarmupSec,
					ThinkTimeMs:       in.ThinkTimeMs,
					ThinkTimeJitterMs: in.ThinkTimeJitterMs,
					MaxRPS:            in.MaxRPS,
					Thresholds:        in.Thresholds,
				}

				execID := domain.NewID("lt-cmd-")
				report, err := r.svc.RunLoadTest(ctx, cfg, execID)
				if err != nil {
					return loadTestRunOutput{}, err
				}
				scrubLoadTestReport(&report)

				out := loadTestRunOutput{Report: report}
				if name := strings.TrimSpace(in.SaveAs); name != "" {
					saved, saveErr := r.svc.SaveLoadTestReport(ctx, domain.SavedLoadTestReport{
						Name:        name,
						RequestID:   target.ID,
						RequestName: target.Name,
						Method:      target.Method,
						URL:         redact.ScrubURL(target.URL),
						Config:      cfg,
						Report:      report,
					})
					if saveErr != nil {
						return loadTestRunOutput{}, saveErr
					}
					out.Saved = &saved
				}

				return out, nil
			},
		),
		Define("loadtest_reports_list",
			"List saved load test reports ordered newest first.",
			`{}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, _ workspaceArg) ([]domain.SavedLoadTestReport, error) {
				items, err := r.svc.ListLoadTestReports(ctx)
				if err != nil {
					return nil, err
				}
				for i := range items {
					items[i].URL = redact.ScrubURL(items[i].URL)
					scrubLoadTestReport(&items[i].Report)
				}
				return items, nil
			},
		),
		Define("loadtest_reports_get",
			"Get a single saved load test report by ID.",
			`{"id":"lt-123"}`, domain.AgentScopeRead,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (domain.SavedLoadTestReport, error) {
				id := strings.TrimSpace(in.ID)
				if id == "" {
					return domain.SavedLoadTestReport{}, usageErrorf("id is required; call loadtest_reports_list first")
				}

				items, err := r.svc.ListLoadTestReports(ctx)
				if err != nil {
					return domain.SavedLoadTestReport{}, err
				}
				for i := range items {
					if items[i].ID == id {
						items[i].URL = redact.ScrubURL(items[i].URL)
						scrubLoadTestReport(&items[i].Report)
						return items[i], nil
					}
				}
				return domain.SavedLoadTestReport{}, usageErrorf("load test report %q not found", id)
			},
		),
		Define("loadtest_reports_save",
			"Save or rename a load test report with a custom name.",
			`{"name":"prod-smoke-v1","config":{},"report":{}}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in loadTestSaveInput) (domain.SavedLoadTestReport, error) {
				if strings.TrimSpace(in.Name) == "" {
					return domain.SavedLoadTestReport{}, usageErrorf("name is required")
				}
				scrubLoadTestReport(&in.Report)
				return r.svc.SaveLoadTestReport(ctx, domain.SavedLoadTestReport{
					ID:          in.ID,
					Name:        in.Name,
					RequestID:   in.RequestID,
					RequestName: in.RequestName,
					Method:      in.Method,
					URL:         in.URL,
					Config:      in.Config,
					Report:      in.Report,
				})
			},
		),
		Define("loadtest_reports_delete",
			"Delete a saved load test report by ID.",
			`{"id":"lt-123"}`, domain.AgentScopeEdit,
			func(ctx context.Context, r *Registry, _ CallContext, in idInput) (deletedOutput, error) {
				id := strings.TrimSpace(in.ID)
				if id == "" {
					return deletedOutput{}, usageErrorf("id is required; call loadtest_reports_list first")
				}
				if err := r.svc.DeleteLoadTestReport(ctx, id); err != nil {
					return deletedOutput{}, err
				}
				return deletedOutput{Deleted: id}, nil
			},
		),
	}
}
