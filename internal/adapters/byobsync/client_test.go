package byobsync_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/byobsync"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestComputeConflicts(t *testing.T) {
	now := time.Now().UTC()
	localReqs := []domain.Request{{
		ID:        "req-1",
		Name:      "Login",
		Method:    domain.MethodPOST,
		URL:       "https://local.test/login",
		UpdatedAt: now,
	}}
	remote := byobsync.SyncBundle{
		Requests: []domain.Request{{
			ID:        "req-1",
			Name:      "Login",
			Method:    domain.MethodPOST,
			URL:       "https://prod.test/v2/login",
			UpdatedAt: now.Add(time.Minute),
		}},
	}

	conflicts := byobsync.ComputeConflicts(nil, localReqs, nil, remote)
	require.Len(t, conflicts, 1)
	assert.Equal(t, "request", conflicts[0].EntityType)
	assert.Contains(t, conflicts[0].LocalSummary, "local.test")
	assert.Contains(t, conflicts[0].RemoteSummary, "prod.test")
}
