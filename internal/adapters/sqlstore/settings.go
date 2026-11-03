package sqlstore

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// GetSettings returns the user's settings. While a settings mirror is attached (Postgres active)
// the local bootstrap store is authoritative, so the backend choice, DSN placeholder, proxy and
// sync URL always reflect this machine rather than whatever another teammate saved.
func (s *Store) GetSettings(ctx context.Context) (domain.UserSettings, error) {
	if s.settingsMirror != nil {
		return s.settingsMirror.GetSettings(ctx)
	}

	var raw string

	err := s.db.GetContext(ctx, &raw, `SELECT settings_json FROM user_settings WHERE id = 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.DefaultSettings(), nil
	}

	if err != nil {
		return domain.DefaultSettings(), err
	}

	settings := domain.DefaultSettings()
	if err := json.Unmarshal([]byte(raw), &settings); err != nil {
		return domain.DefaultSettings(), err
	}

	if len(settings.Keybindings) == 0 {
		settings.Keybindings = domain.DefaultKeybindings()
	}

	return settings, nil
}

// SaveSettings normalizes and persists settings. With a mirror attached they go to the local
// bootstrap store only; the shared Postgres row is never rewritten, so one user's preferences
// cannot overwrite another's.
func (s *Store) SaveSettings(ctx context.Context, settings domain.UserSettings) (domain.UserSettings, error) {
	settings = normalizeSettings(settings)

	if s.settingsMirror != nil {
		return s.settingsMirror.SaveSettings(ctx, settings)
	}

	raw, err := json.Marshal(settings)
	if err != nil {
		return settings, err
	}

	query := s.rebind(`
		INSERT INTO user_settings (id, settings_json)
		VALUES (1, ?)
		ON CONFLICT(id) DO UPDATE SET settings_json = excluded.settings_json
	`)

	if _, err := s.db.ExecContext(ctx, query, string(raw)); err != nil {
		return settings, err
	}

	return settings, nil
}

func normalizeSettings(settings domain.UserSettings) domain.UserSettings {
	if settings.MaxHistory <= 0 {
		settings.MaxHistory = domain.DefaultMaxHistory
	}

	if settings.UIFontSize <= 0 {
		settings.UIFontSize = 14
	}

	if settings.EditorFontSize <= 0 {
		settings.EditorFontSize = 13
	}

	if len(settings.Keybindings) == 0 {
		settings.Keybindings = domain.DefaultKeybindings()
	}

	return settings
}
