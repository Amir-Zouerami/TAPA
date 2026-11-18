package scripting

import (
	"context"
	"strings"
	"testing"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

func TestExpectSoft_CollectsMultipleFailuresWithoutAborting(t *testing.T) {
	runner := NewGojaRunner()
	script := `
Tapa.test("soft checks", () => {
  Tapa.expect.soft(1).toBe(2);
  Tapa.expect.soft("a").toBe("b");
  Tapa.expect(true).toBe(true);
});
Tapa.test("soft passes", () => {
  Tapa.expect.soft(200).toBe(200);
});
`
	out := runner.RunTestScript(context.Background(), script, domain.ExecutionResult{StatusCode: 200}, nil)
	if out.ScriptError != "" {
		t.Fatalf("unexpected script error: %s", out.ScriptError)
	}
	if len(out.Assertions) != 2 {
		t.Fatalf("got %d assertions, want 2", len(out.Assertions))
	}
	if out.Assertions[0].Passed {
		t.Fatalf("expected first test to fail")
	}
	if !strings.Contains(out.Assertions[0].Error, "2 soft assertions failed") {
		t.Fatalf("unexpected soft failure message: %q", out.Assertions[0].Error)
	}
	if !out.Assertions[1].Passed {
		t.Fatalf("expected second test to pass, got %q", out.Assertions[1].Error)
	}
}

func TestExpectSoft_AsyncTestCapturesFailure(t *testing.T) {
	runner := NewGojaRunner()
	script := `
Tapa.test("async soft fail", async () => {
  await Promise.resolve();
  Tapa.expect.soft(1).toBe(2);
});
`
	out := runner.RunTestScript(context.Background(), script, domain.ExecutionResult{StatusCode: 200}, nil)
	if out.ScriptError != "" {
		t.Fatalf("unexpected script error: %s", out.ScriptError)
	}
	if len(out.Assertions) != 1 {
		t.Fatalf("got %d assertions, want 1", len(out.Assertions))
	}
	if out.Assertions[0].Passed {
		t.Fatalf("expected async soft assertion to fail")
	}
}

func TestExpectPoll_RetriesUntilPassing(t *testing.T) {
	runner := NewGojaRunner()
	script := `
let n = 0;
Tapa.test("poll eventually passes", () => {
  return Tapa.expect.poll(() => ++n, { attempts: 5 }).toBe(3);
});
Tapa.test("poll exhausts retries", () => {
  return Tapa.expect.poll(() => 1, { attempts: 2 }).toBe(9);
});
`
	out := runner.RunTestScript(context.Background(), script, domain.ExecutionResult{StatusCode: 200}, nil)
	if out.ScriptError != "" {
		t.Fatalf("unexpected script error: %s", out.ScriptError)
	}
	if len(out.Assertions) != 2 {
		t.Fatalf("got %d assertions, want 2", len(out.Assertions))
	}
	if !out.Assertions[0].Passed {
		t.Fatalf("expected poll pass, got %q", out.Assertions[0].Error)
	}
	if out.Assertions[1].Passed {
		t.Fatalf("expected poll failure after max attempts")
	}
}
