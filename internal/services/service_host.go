package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func (s *HostService) ParseDeepLink(rawURI string) (domain.DeepLinkAction, error) {
	return domain.ParseDeepLink(rawURI)
}

// ConsumePendingLaunchAction pops and processes any startup tapa:// URI or .tapa archive path.
func (s *HostService) ConsumePendingLaunchAction(ctx context.Context) (domain.LaunchAction, error) {
	s.pendingLaunchMu.Lock()
	args := s.pendingLaunchArgs
	s.pendingLaunchArgs = nil
	s.pendingLaunchMu.Unlock()

	var firstErr error
	for _, arg := range args {
		trimmed := strings.TrimSpace(arg)
		if trimmed == "" {
			continue
		}

		if strings.HasPrefix(strings.ToLower(trimmed), "tapa://") {
			act, err := domain.ParseDeepLink(trimmed)
			if err != nil {
				// A malformed link must not hide a valid argument that follows it.
				if firstErr == nil {
					firstErr = err
				}

				continue
			}

			return domain.LaunchAction{Kind: "deeplink", DeepLink: &act}, nil
		}

		if strings.HasSuffix(strings.ToLower(trimmed), ".tapa") {
			// Importing overwrites workspace entities, so the UI must confirm via ImportTapaArchiveFile first.
			s.registerLaunchArchive(trimmed)

			return domain.LaunchAction{Kind: "archive", FilePath: trimmed}, nil
		}
	}

	if firstErr != nil {
		return domain.LaunchAction{}, firstErr
	}

	return domain.LaunchAction{Kind: "none"}, nil
}

// GetAppInfo reports the running version and platform.
func (s *HostService) GetAppInfo() domain.AppInfo {
	return domain.CurrentAppInfo()
}

// CheckForUpdates asks the release feed whether a newer TAPA exists. An automatic check
// (manual=false) does nothing when the user has turned update checks off; a manual one always
// runs because the user just asked for it.
func (s *HostService) CheckForUpdates(ctx context.Context, manual bool) (domain.UpdateStatus, error) {
	status := domain.UpdateStatus{Current: domain.Version}

	if !manual {
		cfg, err := s.cfg(ctx).GetSettings(ctx)
		if err != nil {
			// Without knowing the user's choice, nothing is sent.
			return status, fmt.Errorf("could not read the update setting: %w", err)
		}

		if !cfg.CheckForUpdates {
			status.Skipped = true

			return status, nil
		}
	}

	if s.updates == nil {
		return status, errors.New("update checks are not available here")
	}

	release, err := s.updates.Latest(ctx)
	if err != nil {
		return status, err
	}

	status.Latest = strings.TrimPrefix(release.Tag, "v")
	status.Available = domain.IsNewerVersion(release.Tag, domain.Version)
	status.Notes = release.Notes
	status.URL = releasePage(release.URL)

	s.releaseMu.Lock()
	s.latestRelease = status.URL
	s.releaseMu.Unlock()

	return status, nil
}

// OpenReleasePage shows the newest release (or the releases list) in the default browser. The
// address comes from the release feed, never from the caller, and must be on TAPA's own page.
func (s *HostService) OpenReleasePage() error {
	if s.opener == nil {
		return errors.New("opening a browser is not available here")
	}

	s.releaseMu.Lock()
	target := s.latestRelease
	s.releaseMu.Unlock()

	return s.opener.OpenURL(releasePage(target))
}

// releasePage returns raw when it is a page of TAPA's releases, and the releases list otherwise.
func releasePage(raw string) string {
	if raw == domain.ReleasesURL || strings.HasPrefix(raw, domain.ReleasesURL+"/") {
		return raw
	}

	return domain.ReleasesURL
}

// OpenDataFolder shows the folder that holds TAPA's data (database, backups) in the file manager.
func (s *HostService) OpenDataFolder(ctx context.Context) error {
	if s.folders == nil {
		return errors.New("opening folders is not available here")
	}

	dir, err := s.storage.DataDir()
	if err != nil {
		return err
	}

	return s.folders.OpenFolder(dir)
}
