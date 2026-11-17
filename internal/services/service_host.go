package services

import (
	"context"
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
