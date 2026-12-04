package services

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func newProxyTestService(t *testing.T) (*Suite, context.Context) {
	t.Helper()
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	return NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters()), ctx
}

func TestSaveSettings_ProxyValidation(t *testing.T) {
	svc, ctx := newProxyTestService(t)

	st := domain.DefaultSettings()
	assert.Equal(t, domain.ProxySystem, st.EffectiveProxyMode(), "system proxy is the default")

	st.ProxyMode = ""
	saved, err := svc.SaveSettings(ctx, st)
	require.NoError(t, err)
	assert.Equal(t, domain.ProxySystem, saved.ProxyMode, "an empty mode means system")

	st.ProxyMode = domain.ProxyCustom
	_, err = svc.SaveSettings(ctx, st)
	require.Error(t, err, "custom needs a URL")

	st.ProxyURL = "ftp://host:21"
	_, err = svc.SaveSettings(ctx, st)
	require.Error(t, err, "unsupported scheme")

	st.ProxyURL = "not a url"
	_, err = svc.SaveSettings(ctx, st)
	require.Error(t, err)

	st.ProxyURL = " http://127.0.0.1:8080 "
	st.ProxyBypass = " *.corp.test "
	saved, err = svc.SaveSettings(ctx, st)
	require.NoError(t, err)
	assert.Equal(t, "http://127.0.0.1:8080", saved.ProxyURL)
	assert.Equal(t, "*.corp.test", saved.ProxyBypass)

	st.ProxyMode = "weird"
	_, err = svc.SaveSettings(ctx, st)
	require.Error(t, err)
}

func TestApplySettingsDefaults_Proxy(t *testing.T) {
	svc, ctx := newProxyTestService(t)

	save := func(mutate func(*domain.UserSettings)) {
		st := domain.DefaultSettings()
		mutate(&st)
		_, err := svc.SaveSettings(ctx, st)
		require.NoError(t, err)
	}

	save(func(*domain.UserSettings) {})
	req := domain.Request{}
	svc.applySettingsDefaults(ctx, &req)
	assert.False(t, req.ProxyOff)
	assert.Empty(t, req.ProxyURL, "system mode leaves the request alone")

	save(func(st *domain.UserSettings) { st.ProxyMode = domain.ProxyNone })
	req = domain.Request{}
	svc.applySettingsDefaults(ctx, &req)
	assert.True(t, req.ProxyOff)

	save(func(st *domain.UserSettings) {
		st.ProxyMode = domain.ProxyCustom
		st.ProxyURL = "http://127.0.0.1:8080"
		st.ProxyBypass = "*.corp.test"
	})
	req = domain.Request{}
	svc.applySettingsDefaults(ctx, &req)
	assert.False(t, req.ProxyOff)
	assert.Equal(t, "http://127.0.0.1:8080", req.ProxyURL)
	assert.Equal(t, "*.corp.test", req.ProxyBypass)

	// A proxy set on the request itself wins over the setting.
	req = domain.Request{ProxyURL: "http://10.0.0.1:3128"}
	svc.applySettingsDefaults(ctx, &req)
	assert.Equal(t, "http://10.0.0.1:3128", req.ProxyURL)
	assert.Empty(t, req.ProxyBypass)
}

func TestSettings_LegacyProxyURLReadsAsCustom(t *testing.T) {
	svc, ctx := newProxyTestService(t)

	// Settings stored before the proxy mode existed: a URL and no mode.
	legacy := domain.DefaultSettings()
	legacy.ProxyMode = ""
	legacy.ProxyURL = "http://127.0.0.1:8080"
	_, err := svc.cfg().SaveSettings(ctx, legacy)
	require.NoError(t, err)

	got, err := svc.GetSettings(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.ProxyCustom, got.ProxyMode, "the UI must show what is actually applied")

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)
	assert.Equal(t, domain.ProxyCustom, snap.Settings.ProxyMode)

	req := domain.Request{}
	svc.applySettingsDefaults(ctx, &req)
	assert.Equal(t, "http://127.0.0.1:8080", req.ProxyURL)
}
