package sqlstore

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

var _ ports.LoadTestReportStore = (*Store)(nil)

type loadTestReportRow struct {
	ID          string `db:"id"`
	Name        string `db:"name"`
	RequestID   string `db:"request_id"`
	RequestName string `db:"request_name"`
	Method      string `db:"method"`
	URL         string `db:"url"`
	ConfigJSON  string `db:"config_json"`
	ReportJSON  string `db:"report_json"`
	CreatedAt   string `db:"created_at"`
}

// ListLoadTestReports returns all saved load test reports ordered newest first.
func (s *Store) ListLoadTestReports(ctx context.Context) ([]domain.SavedLoadTestReport, error) {
	var rows []loadTestReportRow
	query := s.rebind(`
		SELECT id, name, request_id, request_name, method, url, config_json, report_json, created_at
		FROM load_test_reports
		ORDER BY created_at DESC
	`)
	if err := s.db.SelectContext(ctx, &rows, query); err != nil {
		return nil, fmt.Errorf("list load test reports: %w", err)
	}

	out := make([]domain.SavedLoadTestReport, 0, len(rows))
	for _, row := range rows {
		var cfg domain.LoadTestConfig
		if err := json.Unmarshal([]byte(row.ConfigJSON), &cfg); err != nil {
			log.Printf("sqlstore: load_test_reports %q has unreadable config_json: %v", row.ID, err)
			continue
		}
		var rep domain.LoadTestReport
		if err := json.Unmarshal([]byte(row.ReportJSON), &rep); err != nil {
			log.Printf("sqlstore: load_test_reports %q has unreadable report_json: %v", row.ID, err)
			continue
		}

		ts, _ := time.Parse(time.RFC3339Nano, row.CreatedAt)
		out = append(out, domain.SavedLoadTestReport{
			ID:          row.ID,
			Name:        row.Name,
			RequestID:   row.RequestID,
			RequestName: row.RequestName,
			Method:      domain.HTTPMethod(row.Method),
			URL:         row.URL,
			Config:      cfg,
			Report:      rep,
			CreatedAt:   ts,
		})
	}

	return out, nil
}

// SaveLoadTestReport inserts or replaces a named load test report.
func (s *Store) SaveLoadTestReport(ctx context.Context, saved domain.SavedLoadTestReport) (domain.SavedLoadTestReport, error) {
	if saved.ID == "" {
		saved.ID = domain.NewID("lt-")
	}
	if saved.CreatedAt.IsZero() {
		saved.CreatedAt = time.Now().UTC()
	}

	cfgRaw, err := json.Marshal(saved.Config)
	if err != nil {
		return domain.SavedLoadTestReport{}, fmt.Errorf("encode load test config: %w", err)
	}

	repRaw, err := json.Marshal(saved.Report)
	if err != nil {
		return domain.SavedLoadTestReport{}, fmt.Errorf("encode load test report: %w", err)
	}

	query := s.rebind(`
		INSERT INTO load_test_reports (id, name, request_id, request_name, method, url, config_json, report_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			request_id = excluded.request_id,
			request_name = excluded.request_name,
			method = excluded.method,
			url = excluded.url,
			config_json = excluded.config_json,
			report_json = excluded.report_json
	`)

	if _, err := s.db.ExecContext(ctx, query,
		saved.ID,
		saved.Name,
		saved.RequestID,
		saved.RequestName,
		string(saved.Method),
		saved.URL,
		string(cfgRaw),
		string(repRaw),
		formatTime(saved.CreatedAt),
	); err != nil {
		return domain.SavedLoadTestReport{}, fmt.Errorf("save load test report: %w", err)
	}

	return saved, nil
}

// DeleteLoadTestReport removes a saved load test report by ID.
func (s *Store) DeleteLoadTestReport(ctx context.Context, id string) error {
	query := s.rebind(`DELETE FROM load_test_reports WHERE id = ?`)
	if _, err := s.db.ExecContext(ctx, query, id); err != nil {
		return fmt.Errorf("delete load test report: %w", err)
	}

	return nil
}
