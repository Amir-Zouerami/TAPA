package scripting_test

import (
	"context"
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func BenchmarkGoja_SimpleTest(b *testing.B) {
	r := scripting.NewGojaRunner()
	ctx := context.Background()
	res := domain.ExecutionResult{StatusCode: 200, StatusText: "OK", Body: `{"ok":true,"id":42}`}

	b.ResetTimer()
	for b.Loop() {
		out := r.RunTestScript(ctx, `Tapa.test("status", () => Tapa.expect(Tapa.response.status).toBe(200));`, res, nil)
		if out.ScriptError != "" || len(out.Assertions) != 1 || !out.Assertions[0].Passed {
			b.Fatalf("unexpected result: %+v", out)
		}
	}
}

func BenchmarkGoja_FakerCall(b *testing.B) {
	r := scripting.NewGojaRunner()
	ctx := context.Background()
	req := domain.Request{Method: domain.MethodGET, URL: "https://example.test"}

	b.ResetTimer()
	for b.Loop() {
		_, err := r.RunPreRequestScript(ctx, `Tapa.variables.set("name", Tapa.faker.person.fullName());`, req, nil)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGoja_PMScript(b *testing.B) {
	r := scripting.NewGojaRunner()
	ctx := context.Background()
	res := domain.ExecutionResult{StatusCode: 200, StatusText: "OK", Body: `{"token":"abc123"}`}

	b.ResetTimer()
	for b.Loop() {
		out := r.RunTestScript(ctx, `
			pm.test("ok", () => {
				pm.response.to.have.status(200);
				pm.expect(pm.response.json().token).toBe("abc123");
			});
		`, res, nil)
		if out.ScriptError != "" || len(out.Assertions) != 1 || !out.Assertions[0].Passed {
			b.Fatalf("unexpected result: %+v", out)
		}
	}
}
