package services

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type fakeFeed struct {
	release domain.ReleaseInfo
	err     error
	calls   int
}

func (f *fakeFeed) Latest(context.Context) (domain.ReleaseInfo, error) {
	f.calls++

	return f.release, f.err
}

type fakeOpener struct{ opened []string }

func (o *fakeOpener) OpenURL(u string) error {
	o.opened = append(o.opened, u)

	return nil
}

func updateSuite(t *testing.T, feed *fakeFeed) *Suite {
	t.Helper()

	store, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	ad := testAdapters()
	ad.Updates = feed

	return NewSuite(store, store, store, memSecrets{}, nil, nil, ad)
}

func TestCheckForUpdatesFindsANewerRelease(t *testing.T) {
	feed := &fakeFeed{release: domain.ReleaseInfo{
		Tag: "v99.0.0", URL: domain.ReleasesURL + "/tag/v99.0.0", Notes: "n",
	}}
	svc := updateSuite(t, feed)

	got, err := svc.CheckForUpdates(context.Background(), false)
	require.NoError(t, err)
	assert.True(t, got.Available)
	assert.Equal(t, "99.0.0", got.Latest)
	assert.Equal(t, domain.Version, got.Current)
	assert.Equal(t, domain.ReleasesURL+"/tag/v99.0.0", got.URL)
}

func TestCheckForUpdatesSaysUpToDate(t *testing.T) {
	svc := updateSuite(t, &fakeFeed{release: domain.ReleaseInfo{Tag: "v" + domain.Version}})

	got, err := svc.CheckForUpdates(context.Background(), true)
	require.NoError(t, err)
	assert.False(t, got.Available)
	assert.Equal(t, domain.Version, got.Latest)
}

func TestAutomaticCheckSendsNothingWhenTurnedOff(t *testing.T) {
	ctx := context.Background()
	feed := &fakeFeed{release: domain.ReleaseInfo{Tag: "v99.0.0"}}
	svc := updateSuite(t, feed)

	cfg, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	assert.True(t, cfg.CheckForUpdates, "checks are on by default")

	cfg.CheckForUpdates = false
	_, err = svc.SaveSettings(ctx, cfg)
	require.NoError(t, err)

	got, err := svc.CheckForUpdates(ctx, false)
	require.NoError(t, err)
	assert.True(t, got.Skipped)
	assert.False(t, got.Available)
	assert.Zero(t, feed.calls)

	// The user asking by hand still works.
	got, err = svc.CheckForUpdates(ctx, true)
	require.NoError(t, err)
	assert.True(t, got.Available)
	assert.Equal(t, 1, feed.calls)
}

func TestCheckForUpdatesReportsFeedFailures(t *testing.T) {
	svc := updateSuite(t, &fakeFeed{err: errors.New("could not reach GitHub")})

	_, err := svc.CheckForUpdates(context.Background(), true)
	assert.ErrorContains(t, err, "could not reach GitHub")
}

func TestOpenReleasePageOnlyOpensTapasReleases(t *testing.T) {
	feed := &fakeFeed{release: domain.ReleaseInfo{Tag: "v99.0.0", URL: "https://evil.example/phish"}}
	svc := updateSuite(t, feed)
	opener := &fakeOpener{}
	AttachURLOpener(svc, opener)

	require.NoError(t, svc.OpenReleasePage())
	assert.Equal(t, []string{domain.ReleasesURL}, opener.opened)

	_, err := svc.CheckForUpdates(context.Background(), true)
	require.NoError(t, err)
	require.NoError(t, svc.OpenReleasePage())
	assert.Equal(t, domain.ReleasesURL, opener.opened[1], "a foreign address is never opened")

	feed.release.URL = domain.ReleasesURL + "/tag/v99.0.0"
	_, err = svc.CheckForUpdates(context.Background(), true)
	require.NoError(t, err)
	require.NoError(t, svc.OpenReleasePage())
	assert.Equal(t, domain.ReleasesURL+"/tag/v99.0.0", opener.opened[2])
}

func TestOpenReleasePageNeedsABrowser(t *testing.T) {
	assert.Error(t, updateSuite(t, &fakeFeed{}).OpenReleasePage())
}
