package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

type fakeSaver struct {
	name string
	data []byte
	path string
}

func (f *fakeSaver) SaveFile(_ context.Context, name string, data []byte) (string, error) {
	f.name, f.data = name, data

	return f.path, nil
}

func TestSaveResponseToFile_WritesTheExactBytesOfABinaryResponse(t *testing.T) {
	payload := []byte{0x89, 'P', 'N', 'G', 0, 1, 2, 0xff, 0xfe}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "s.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), nil, testAdapters())
	saver := &fakeSaver{path: "/chosen/logo.png"}
	AttachFileSaver(svc, saver)

	_, err = svc.SaveCollection(ctx, domain.Collection{ID: "c1", Name: "C"})
	require.NoError(t, err)

	req, err := svc.SaveRequest(ctx, domain.Request{
		ID: "r1", CollectionID: "c1", Name: "R", Method: domain.MethodGET, URL: srv.URL,
		VerifySSL: true, TimeoutMs: 5000, AutoEncodeURL: true,
	})
	require.NoError(t, err)

	res, err := svc.ExecuteRequest(ctx, req, "", "")
	require.NoError(t, err)
	require.True(t, res.IsBinary)

	path, err := svc.SaveResponseToFile(ctx, res.ExecutedAt, "logo.png")
	require.NoError(t, err)
	assert.Equal(t, "/chosen/logo.png", path)
	assert.Equal(t, "logo.png", saver.name)
	assert.Equal(t, payload, saver.data, "binary payloads must be saved byte for byte")
}

func TestSaveResponseToFile_Errors(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "s.sqlite"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = store.Close() })

	svc := NewSuite(store, store, store, memSecrets{}, httpx.NewExecutor(), nil, testAdapters())

	_, err = svc.SaveResponseToFile(ctx, time.Now(), "x")
	assert.ErrorContains(t, err, "not available", "no dialog installed")

	AttachFileSaver(svc, &fakeSaver{})
	_, err = svc.SaveResponseToFile(ctx, time.Now(), "x")
	assert.ErrorContains(t, err, "send the request again", "unknown response")
}
