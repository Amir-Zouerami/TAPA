// Package updates asks GitHub which TAPA release is the newest. It sends nothing about the
// user or their machine: one anonymous GET of the public "latest release" document.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync/httpguard"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const (
	latestReleaseURL = "https://api.github.com/repos/Amir-Zouerami/TAPA/releases/latest"
	maxFeedBytes     = 1 << 20
	maxNotesRunes    = 4000
)

// Checker reads the latest published (not draft, not pre-release) GitHub release.
type Checker struct {
	client *http.Client
	url    string
}

// NewChecker creates a Checker for TAPA's GitHub repository.
func NewChecker() *Checker {
	return &Checker{client: httpguard.NewClient(10 * time.Second), url: latestReleaseURL}
}

// Latest fetches the newest release.
func (c *Checker) Latest(ctx context.Context) (domain.ReleaseInfo, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url, nil)
	if err != nil {
		return domain.ReleaseInfo{}, err
	}

	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "TAPA-update-check")

	res, err := c.client.Do(req)
	if err != nil {
		return domain.ReleaseInfo{}, fmt.Errorf("could not reach GitHub: %w", err)
	}
	defer func() { _ = res.Body.Close() }()

	if res.StatusCode == http.StatusNotFound {
		return domain.ReleaseInfo{}, errors.New("no TAPA release has been published yet")
	}

	if res.StatusCode != http.StatusOK {
		return domain.ReleaseInfo{}, fmt.Errorf("the release feed answered with status %d", res.StatusCode)
	}

	var body struct {
		Tag         string `json:"tag_name"`
		URL         string `json:"html_url"`
		Notes       string `json:"body"`
		PublishedAt string `json:"published_at"`
	}

	if err := json.NewDecoder(io.LimitReader(res.Body, maxFeedBytes)).Decode(&body); err != nil {
		return domain.ReleaseInfo{}, fmt.Errorf("the release feed's answer could not be read: %w", err)
	}

	if strings.TrimSpace(body.Tag) == "" {
		return domain.ReleaseInfo{}, errors.New("the release feed named no release")
	}

	notes := []rune(body.Notes)
	if len(notes) > maxNotesRunes {
		notes = notes[:maxNotesRunes]
	}

	return domain.ReleaseInfo{
		Tag:         body.Tag,
		URL:         body.URL,
		Notes:       string(notes),
		PublishedAt: body.PublishedAt,
	}, nil
}
