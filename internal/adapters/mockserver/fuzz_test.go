package mockserver

import (
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func FuzzRoutePatterns(f *testing.F) {
	f.Add("{{baseUrl}}/users/:id/x?y=http://z#f")
	f.Add("https://h:8080/a/{b}/{{c}}")
	f.Add("(((/[")

	f.Fuzz(func(_ *testing.T, url string) {
		routes := compileRoutes(
			[]domain.Request{{ID: "r", Method: domain.MethodGET, URL: url}},
			[]domain.RequestExample{{ID: "e", RequestID: "r"}},
		)
		_ = findRoute(routes, "GET", url)
		_ = pathExists(routes, url)
		_ = extractRoutePath(url)
	})
}
