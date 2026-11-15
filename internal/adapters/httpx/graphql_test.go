package httpx_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/httpx"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestIntrospectGraphQL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"__schema": map[string]any{
					"queryType":    map[string]any{"name": "Query"},
					"mutationType": nil,
					"types": []map[string]any{
						{
							"kind":   "OBJECT",
							"name":   "__Schema",
							"fields": []map[string]any{{"name": "types", "type": map[string]any{"name": "String"}}},
						},
						{
							"kind": "OBJECT",
							"name": "Query",
							"fields": []map[string]any{
								{
									"name": "user",
									"args": []map[string]any{
										{"name": "id", "type": map[string]any{"kind": "NON_NULL", "ofType": map[string]any{"kind": "SCALAR", "name": "ID"}}},
									},
									"type": map[string]any{"kind": "OBJECT", "name": "User"},
								},
							},
						},
					},
				},
			},
		})
	}))
	defer srv.Close()

	summary, err := httpx.IntrospectGraphQL(context.Background(), httpx.NewExecutor(), domain.Request{
		ID:        "gql-1",
		URL:       srv.URL,
		VerifySSL: true,
	}, domain.VariableScope{})
	require.NoError(t, err)
	assert.Equal(t, "Query", summary.QueryType)
	require.Len(t, summary.Types, 1)
	assert.Equal(t, "Query", summary.Types[0].Name)
	require.Len(t, summary.Types[0].Fields, 1)
	assert.Equal(t, "user", summary.Types[0].Fields[0].Name)
	assert.Equal(t, []string{"id: ID!"}, summary.Types[0].Fields[0].Args)
}

func TestIntrospectGraphQL_WrappedTypesAndLargeSchema(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{"data":{"__schema":{"queryType":{"name":"Query"},"types":[`)
	sb.WriteString(`{"kind":"OBJECT","name":"Query","fields":[{"name":"ids","args":[],"type":{"kind":"NON_NULL","ofType":{"kind":"LIST","ofType":{"kind":"NON_NULL","ofType":{"kind":"SCALAR","name":"Int"}}}}}]},`)
	sb.WriteString(`{"kind":"ENUM","name":"Color","enumValues":[{"name":"RED"}]},`)
	sb.WriteString(`{"kind":"INPUT_OBJECT","name":"In","inputFields":[{"name":"a","type":{"kind":"SCALAR","name":"String"}}]}`)
	for i := 0; i < 40000; i++ {
		fmt.Fprintf(&sb, `,{"kind":"SCALAR","name":"Pad%d","description":"padding to exceed the inline cap padding padding padding"}`, i)
	}
	sb.WriteString(`]}}}`)
	payload := sb.String()
	require.Greater(t, len(payload), 2*1024*1024)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer srv.Close()

	summary, err := httpx.IntrospectGraphQL(context.Background(), httpx.NewExecutor(),
		domain.Request{URL: srv.URL, VerifySSL: true, TimeoutMs: 10000}, domain.VariableScope{})
	require.NoError(t, err)

	byName := map[string]httpx.GraphQLTypeSummary{}
	for _, ty := range summary.Types {
		byName[ty.Name] = ty
	}
	assert.Equal(t, "[Int!]!", byName["Query"].Fields[0].TypeName)
	assert.Equal(t, []string{"RED"}, byName["Color"].EnumValues)
	assert.Equal(t, "String", byName["In"].InputFields[0].TypeName)
	assert.Len(t, summary.Types, 40003)
}
