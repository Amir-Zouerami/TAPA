package sqlstore

import (
	"context"
	"fmt"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// seedDefaults populates a brand-new database with a starter collection, environment and
// default settings. The settings row doubles as the "already initialized" marker, so starter
// items a user deleted are never resurrected.
func (s *Store) seedDefaults(ctx context.Context) error {
	var settingsCount int
	if err := s.db.GetContext(ctx, &settingsCount, `SELECT COUNT(*) FROM user_settings WHERE id = 1`); err != nil {
		return fmt.Errorf("check settings seed: %w", err)
	}

	if settingsCount > 0 {
		return nil
	}

	if err := s.seedStarterCollection(ctx); err != nil {
		return err
	}

	if err := s.seedStarterEnvironment(ctx); err != nil {
		return err
	}

	_, err := s.SaveSettings(ctx, domain.DefaultSettings())

	return err
}

func (s *Store) seedStarterCollection(ctx context.Context) error {
	var count int
	if err := s.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM collections`); err != nil {
		return fmt.Errorf("check collections seed: %w", err)
	}

	if count > 0 {
		return nil
	}

	now := time.Now().UTC()

	col := domain.Collection{
		ID:          "col-starter",
		Name:        "Starter Workspace",
		Description: "Sample requests to explore TAPA's Campfire Lantern workbench.",
		Position:    0,
		UpdatedAt:   now,
	}

	if _, err := s.SaveCollection(ctx, col); err != nil {
		return err
	}

	if _, err := s.SaveRequest(ctx, starterGetRequest(col.ID, now)); err != nil {
		return err
	}

	_, err := s.SaveRequest(ctx, starterPostRequest(col.ID, now))

	return err
}

func (s *Store) seedStarterEnvironment(ctx context.Context) error {
	var count int
	if err := s.db.GetContext(ctx, &count, `SELECT COUNT(*) FROM environments`); err != nil {
		return fmt.Errorf("check environments seed: %w", err)
	}

	if count > 0 {
		return nil
	}

	_, err := s.SaveEnvironment(ctx, domain.Environment{
		ID:   "env-local",
		Name: "Local / HTTPBin",
		Variables: []domain.KeyValue{
			{ID: "v-1", Key: "baseUrl", Value: "https://httpbin.org", Enabled: true},
		},
		UpdatedAt: time.Now().UTC(),
	})

	return err
}

func starterGetRequest(collectionID string, now time.Time) domain.Request {
	return domain.Request{
		ID:           "req-httpbin-get",
		CollectionID: collectionID,
		Name:         "Echo GET Request",
		Method:       domain.MethodGET,
		URL:          "{{baseUrl}}/get",
		QueryParams: []domain.KeyValue{
			{ID: "qp-1", Key: "source", Value: "tapa", Enabled: true},
		},
		Headers: []domain.KeyValue{
			{ID: "hd-1", Key: "Accept", Value: "application/json", Enabled: true},
		},
		Auth:            domain.AuthConfig{Type: domain.AuthNone},
		BodyFormat:      domain.BodyNone,
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		TestScript:      "Tapa.test(\"Status is 200\", () => {\n  Tapa.expect(Tapa.response.status).toBe(200);\n});",
		Position:        0,
		UpdatedAt:       now,
	}
}

func starterPostRequest(collectionID string, now time.Time) domain.Request {
	return domain.Request{
		ID:           "req-httpbin-post",
		CollectionID: collectionID,
		Name:         "Create Resource (POST)",
		Method:       domain.MethodPOST,
		URL:          "{{baseUrl}}/post",
		Headers: []domain.KeyValue{
			{ID: "hd-2", Key: "Content-Type", Value: "application/json", Enabled: true},
		},
		Auth:            domain.AuthConfig{Type: domain.AuthNone},
		BodyFormat:      domain.BodyJSON,
		Body:            "{\n  \"app\": \"TAPA\",\n  \"requestId\": \"{{$uuid}}\"\n}",
		TimeoutMs:       30000,
		FollowRedirects: true,
		MaxRedirects:    10,
		VerifySSL:       true,
		AutoEncodeURL:   true,
		Position:        1,
		UpdatedAt:       now,
	}
}
