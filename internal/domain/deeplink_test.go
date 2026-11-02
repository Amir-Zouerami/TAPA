package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestParseDeepLink(t *testing.T) {
	act, err := domain.ParseDeepLink("tapa://request/req-httpbin-get")
	require.NoError(t, err)
	assert.Equal(t, "request", act.Kind)
	assert.Equal(t, "req-httpbin-get", act.TargetID)

	sch, err := domain.ParseDeepLink("tapa://schematica/inst-1/proj-api")
	require.NoError(t, err)
	assert.Equal(t, "inst-1", sch.TargetID)
	assert.Equal(t, "proj-api", sch.Secondary)

	sendAct, err := domain.ParseDeepLink("tapa://send?method=post&url=https://httpbin.org/post")
	require.NoError(t, err)
	assert.Equal(t, "POST", sendAct.Method)
	assert.Equal(t, "https://httpbin.org/post", sendAct.URL)
}
