package scripting

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// hostile runs script as a pre-request script and reports how long it took and whether it errored.
// The process surviving at all is the main assertion: Go stack overflow is fatal, not recoverable.
func hostile(t *testing.T, script string) (time.Duration, error) {
	t.Helper()

	start := time.Now()
	_, _, err := NewGojaRunner().RunPreRequest(context.Background(), script, domain.Request{}, map[string]string{})

	return time.Since(start), err
}

// Deliberately not covered here: `new Array(1e9).fill(0)` and deep `JSON.stringify` are abandoned
// after the time limit but their goroutines keep running (about 200 MB/s of allocation for the
// array case). Running them would bloat every test run; see docs/REVIEW-3.md.

func TestHostile_DeepJSONParse(t *testing.T) {
	d, err := hostile(t, `JSON.parse('['.repeat(2000000))`)
	t.Logf("took %v err=%v", d, err)
	assert.Less(t, d, 10*time.Second)
}

func TestHostile_FlatInfinityOnDeepArray(t *testing.T) {
	d, err := hostile(t, `var a = []; var c = a; for (var i = 0; i < 1000000; i++) { var n = []; c.push(n); c = n; } a.flat(Infinity)`)
	t.Logf("took %v err=%v", d, err)
	assert.Less(t, d, 10*time.Second)
}

func TestHostile_ExponentialStringGrowth(t *testing.T) {
	d, err := hostile(t, `var s = 'x'; for (;;) { s = s + s; }`)
	t.Logf("took %v err=%v", d, err)
	assert.Less(t, d, 10*time.Second)
}

func TestHostile_ToStringRecursion(t *testing.T) {
	d, err := hostile(t, `var o = {}; o.toString = function () { return '' + o; }; '' + o`)
	t.Logf("took %v err=%v", d, err)
	assert.Less(t, d, 10*time.Second)
}

func TestHostile_SortComparatorThatNeverSettles(t *testing.T) {
	d, err := hostile(t, `var a = []; for (var i = 0; i < 200000; i++) a.push(i); a.sort(function () { return Math.random() - 0.5; }); while (true) {}`)
	t.Logf("took %v err=%v", d, err)
	assert.Less(t, d, 10*time.Second)
}
