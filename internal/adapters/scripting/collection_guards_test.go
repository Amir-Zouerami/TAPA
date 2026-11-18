package scripting

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each memory-exhaustion vector must be refused immediately, not abandoned after the time limit.
func TestCollectionGuards_RefuseHugeAllocationsImmediately(t *testing.T) {
	attacks := map[string]string{
		"new Array(n).fill":       `new Array(1e9).fill(0)`,
		"Array(n).join":           `Array(1e9).join('x')`,
		"length setter then fill": `var a = []; a.length = 1e9; a.fill(0)`,
		"Array.apply spread":      `Array.apply(null, {length: 1e9})`,
		"concat of huge":          `var a = []; a.length = 1e9; [].concat(a)`,
		"new ArrayBuffer":         `new ArrayBuffer(1e10)`,
		"new Uint8Array":          `new Uint8Array(1e10)`,
		"new Float64Array":        `new Float64Array(1e9)`,
	}

	for name, script := range attacks {
		t.Run(name, func(t *testing.T) {
			d, err := hostile(t, script)
			require.Error(t, err, "the script must be rejected")
			assert.Less(t, d, 500*time.Millisecond, "rejection is immediate, not a timeout")
			assert.NotContains(t, err.Error(), "abandoned")
		})
	}
}

func TestCollectionGuards_OrdinaryArrayAndBufferCodeStillWorks(t *testing.T) {
	script := `
	  var a = new Array(5).fill(1);
	  var b = Array(3);
	  var c = [1, 2].concat([3, 4]).slice(1).reverse().sort();
	  class Stack extends Array {}
	  var s = new Stack(); s.push(1);
	  var big = new Array(300000).fill(0);
	  var u = new Uint8Array(1024);
	  var buf = new ArrayBuffer(4096);
	  if (a.length !== 5 || b.length !== 3 || c.join(',') !== '2,3,4') throw new Error('basic arrays broke');
	  if (!(a instanceof Array) || !Array.isArray(a) || !(s instanceof Array) || !(s instanceof Stack)) throw new Error('identity broke');
	  if (Array.from({length: 3}, function (_, i) { return i; }).join('') !== '012') throw new Error('Array.from broke');
	  if (big.length !== 300000 || u.length !== 1024 || buf.byteLength !== 4096) throw new Error('sizes broke');
	  Math.max.apply(null, [1, 2, 3]);
	`

	_, err := hostile(t, script)
	assert.NoError(t, err)
}
