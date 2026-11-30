package mockserver

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestCompileRoutes_LiteralBeforeParam(t *testing.T) {
	reqs := []domain.Request{
		{ID: "a", Method: domain.MethodGET, URL: "{{baseUrl}}/users/:id"},
		{ID: "b", Method: domain.MethodGET, URL: "{{baseUrl}}/users/me"},
	}
	exs := []domain.RequestExample{{ID: "ea", RequestID: "a"}, {ID: "eb", RequestID: "b"}}
	routes := compileRoutes(reqs, exs)
	require.Len(t, routes, 2)
	assert.Equal(t, "eb", routes[0].exampleID)
}

func TestExtractRoutePath(t *testing.T) {
	cases := map[string]string{
		"https://api.example.com/users/1?x=a://b": "/users/1",
		"http://localhost:3000":                   "/",
		"localhost:3000/users":                    "/users",
		"127.0.0.1:8080/x/y":                      "/x/y",
		"api.example.com/users":                   "/users",
		"api.example.com":                         "/",
		"{{baseUrl}}/users/:id":                   "/users/:id",
		"users/me":                                "/users/me",
		"/v1/users:search":                        "/v1/users:search",
		"":                                        "/",
	}

	for in, want := range cases {
		assert.Equal(t, want, extractRoutePath(in), in)
	}
}

func TestCompilePath_SegmentAlignedParams(t *testing.T) {
	match := func(pattern, path string) bool {
		re, _, _, err := compilePath(pattern)
		require.NoError(t, err)
		return re.MatchString(path)
	}

	assert.True(t, match("/users/:id", "/users/42"))
	assert.True(t, match("/users/:id", "/users/42/"), "trailing slash is accepted")
	assert.False(t, match("/users/:id", "/users/42/extra"))
	assert.True(t, match("/v1/users:search", "/v1/users:search"))
	assert.False(t, match("/v1/users:search", "/v1/usersX"), "colon inside a segment stays literal")
	assert.True(t, match("/files/{name}.json", "/files/a.json"))
	assert.True(t, match("/a/{{ver}}/b", "/a/v2/b"))
	assert.True(t, match("/", "/"))
	assert.False(t, match("/", "/x"))
}

func TestCompileRoutes_DeterministicPrecedence(t *testing.T) {
	reqs := []domain.Request{
		{ID: "r1", Method: domain.MethodGET, URL: "/a/:x/b"},
		{ID: "r2", Method: domain.MethodGET, URL: "/a/b/:y"},
		{ID: "r3", Method: domain.MethodGET, URL: "/a/:x/:z"},
		{ID: "r4", Method: domain.MethodGET, URL: "/a/b/c"},
	}
	exs := []domain.RequestExample{
		{ID: "e1", RequestID: "r1"}, {ID: "e2", RequestID: "r2"},
		{ID: "e3", RequestID: "r3"}, {ID: "e4", RequestID: "r4"},
	}

	order := func(rs []domain.Request) []string {
		var ids []string
		for _, rt := range compileRoutes(rs, exs) {
			ids = append(ids, rt.reqID)
		}
		return ids
	}

	want := []string{"r4", "r2", "r1", "r3"}
	assert.Equal(t, want, order(reqs))

	reversed := []domain.Request{reqs[3], reqs[2], reqs[1], reqs[0]}
	assert.Equal(t, want, order(reversed), "input order must not matter")
}
