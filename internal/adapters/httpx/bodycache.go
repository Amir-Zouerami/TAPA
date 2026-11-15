package httpx

import (
	"container/list"
	"strconv"
	"sync"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

// Defaults for the full-body cache that backs server-side filtering of truncated responses.
const (
	maxCachedBodies     = 16
	maxCachedBodyBytes  = 256 * 1024 * 1024 // total across entries
	maxCachedSingleBody = 64 * 1024 * 1024

	// Raw payloads (any content type, as received after content decoding) of the latest responses,
	// so a response can be saved to a file byte for byte, binary downloads included.
	maxRawBodies     = 8
	maxRawBodyBytes  = 128 * 1024 * 1024
	maxRawSingleBody = 64 * 1024 * 1024
)

// ErrBodyNotCached is returned when the full body for a response id is no longer (or never was) held.
var ErrBodyNotCached = domain.ErrBodyNotCached

// bodyCache is a bounded in-memory LRU of full response bodies keyed by response id. It lets the
// WebView receive a capped inline body while jq filtering and GraphQL introspection still see
// every byte, without shipping megabytes across the bridge.
type bodyCache struct {
	mu      sync.Mutex
	order   *list.List // front = most recently used; values are *cachedBody
	byID    map[string]*list.Element
	total   int
	maxN    int
	maxSize int
	maxOne  int
}

type cachedBody struct {
	id   string
	body []byte
}

func newBodyCache(maxEntries, maxTotal, maxOne int) *bodyCache {
	return &bodyCache{
		order:   list.New(),
		byID:    make(map[string]*list.Element),
		maxN:    maxEntries,
		maxSize: maxTotal,
		maxOne:  maxOne,
	}
}

// put stores body under id, evicting least-recently-used entries to stay within the budgets.
// Bodies larger than the single-entry limit are not cached.
func (c *bodyCache) put(id string, body []byte) {
	if len(body) > c.maxOne {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.byID[id]; ok {
		c.total -= len(el.Value.(*cachedBody).body)
		c.order.Remove(el)
		delete(c.byID, id)
	}

	c.byID[id] = c.order.PushFront(&cachedBody{id: id, body: body})
	c.total += len(body)

	for c.order.Len() > c.maxN || c.total > c.maxSize {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}

		entry := oldest.Value.(*cachedBody)
		c.total -= len(entry.body)
		delete(c.byID, entry.id)
		c.order.Remove(oldest)
	}
}

func (c *bodyCache) get(id string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	el, ok := c.byID[id]
	if !ok {
		return nil, false
	}

	c.order.MoveToFront(el)
	return el.Value.(*cachedBody).body, true
}

// ResponseID returns the identifier under which Execute caches the full body of res when the
// inline body was truncated (BodyTruncated). It is derived from ExecutedAt, which the executor
// guarantees is unique per execution.
func ResponseID(res domain.ExecutionResult) string {
	return strconv.FormatInt(res.ExecutedAt.UnixNano(), 36)
}
