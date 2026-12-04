package services

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/sqlite"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestSnapshot_StaysSmallWhileFullDataRemainsReachable(t *testing.T) {
	ctx := context.Background()
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.sqlite"))
	require.NoError(t, err)
	defer store.Close()

	svc := NewSuite(store, store, store, memSecrets{}, nil, nil, testAdapters())

	hugeBody := strings.Repeat("é", 400_000) // 800 KB of multi-byte text
	_, err = svc.SaveExample(ctx, domain.RequestExample{ID: "e1", RequestID: "req-httpbin-get", Name: "big", StatusCode: 200, Body: hugeBody})
	require.NoError(t, err)

	snapshotReq, _ := json.Marshal(domain.Request{ID: "r1", Name: "replay me", Body: strings.Repeat("x", 100_000)})
	require.NoError(t, store.RecordHistory(ctx, domain.HistoryEntry{
		ID: "h1", RequestID: "r1", Method: domain.MethodPOST, URL: "https://x", RequestSnapshot: string(snapshotReq),
		ExecutedAt: time.Now().UTC(),
	}, 100))

	snap, err := svc.GetWorkspaceSnapshot(ctx)
	require.NoError(t, err)

	raw, err := json.Marshal(snap)
	require.NoError(t, err)
	assert.Less(t, len(raw), 100_000, "the snapshot must not carry example bodies or request snapshots wholesale")

	var preview domain.RequestExample
	for _, ex := range snap.Examples {
		if ex.ID == "e1" {
			preview = ex
		}
	}

	assert.Less(t, len(preview.Body), maxExamplePreviewBytes+200)
	assert.Contains(t, preview.Body, "preview:")
	assert.True(t, strings.HasPrefix(preview.Body, "éé"), "the cut is on a rune boundary")

	require.NotEmpty(t, snap.History)
	assert.Empty(t, snap.History[0].RequestSnapshot, "history lists leave the request snapshot out")

	// The full data is still there.
	stored, err := store.ListExamples(ctx, "req-httpbin-get")
	require.NoError(t, err)
	require.Len(t, stored, 1)
	assert.Equal(t, hugeBody, stored[0].Body, "the store keeps the complete example body")

	entry, err := svc.GetHistoryEntry(ctx, "h1")
	require.NoError(t, err)
	assert.Equal(t, string(snapshotReq), entry.RequestSnapshot)

	_, err = svc.GetHistoryEntry(ctx, "missing")
	assert.Error(t, err)

	listed, err := svc.ListHistory(ctx)
	require.NoError(t, err)
	assert.Empty(t, listed[0].RequestSnapshot)
}

func TestMergeEnvUpdates_PreRequestValuesAreReportedAndTestScriptWins(t *testing.T) {
	res := domain.ExecutionResult{}
	res.ScriptOutput.EnvUpdates = map[string]string{"token": "from-test"}

	mergeEnvUpdates(&res, map[string]string{"token": "from-pre", "nonce": "n1"})

	assert.Equal(t, "from-test", res.ScriptOutput.EnvUpdates["token"])
	assert.Equal(t, "n1", res.ScriptOutput.EnvUpdates["nonce"])

	var empty domain.ExecutionResult
	mergeEnvUpdates(&empty, map[string]string{"a": "1"})
	assert.Equal(t, "1", empty.ScriptOutput.EnvUpdates["a"])

	mergeEnvUpdates(&empty, nil) // no-op
}
