// Derived from Discourse app/controllers/user_avatars_controller.rb (© Civilized Discourse Construction Kit, Inc.), licensed under GPLv2. Ported to Go for Disgo; modified 2026-12-06.

package avatars

import (
	"container/list"
	"sync"
	"time"
)

// Limits of the proxy cache. The reference keeps 10,000 files on disk
// (PROXY_CACHE_MAX_ENTRIES); Disgo keeps a bounded set in memory.
const (
	maxEntries = 4096
	maxBytes   = 16 << 20
	// failureTTL is how long a failed download is remembered, so a broken
	// upstream is not asked again for every anonymous request.
	failureTTL = time.Minute
)

type entry struct {
	key     string
	body    []byte
	failed  bool
	expires time.Time // failures only
}

// call is a download in flight that concurrent requests share.
type call struct {
	done chan struct{}
	body []byte
	ok   bool
}

// cache is an LRU of downloaded avatars with single flight per key.
type cache struct {
	mu    sync.Mutex
	order *list.List // front is the most recently used
	items map[string]*list.Element
	calls map[string]*call
	bytes int
}

func newCache() *cache {
	return &cache{order: list.New(), items: map[string]*list.Element{}, calls: map[string]*call{}}
}

var proxyCache = newCache()

// ResetCache empties the proxy cache (tests).
func ResetCache() {
	proxyCache = newCache()
}

// get returns the body stored for key, downloading it with load once for any
// number of concurrent callers. ok is false when the download failed.
func (c *cache) get(key string, load func() ([]byte, bool)) ([]byte, bool) {
	c.mu.Lock()
	if el, found := c.items[key]; found {
		e := el.Value.(*entry)
		if !e.failed || time.Now().Before(e.expires) {
			c.order.MoveToFront(el)
			c.mu.Unlock()
			return e.body, !e.failed
		}
		c.remove(el)
	}
	if running, found := c.calls[key]; found {
		c.mu.Unlock()
		<-running.done
		return running.body, running.ok
	}
	running := &call{done: make(chan struct{})}
	c.calls[key] = running
	c.mu.Unlock()

	c.finish(key, running, load)
	return running.body, running.ok
}

// finish runs load for the call in flight and releases its waiters even when
// load panics: a panic counts as a failed download.
func (c *cache) finish(key string, running *call, load func() ([]byte, bool)) {
	defer func() {
		if recover() != nil {
			running.body, running.ok = nil, false
		}
		c.mu.Lock()
		delete(c.calls, key)
		c.add(&entry{key: key, body: running.body, failed: !running.ok, expires: time.Now().Add(failureTTL)})
		c.mu.Unlock()
		close(running.done)
	}()
	running.body, running.ok = load()
}

// add stores e and evicts the least recently used entries over the limits.
func (c *cache) add(e *entry) {
	c.items[e.key] = c.order.PushFront(e)
	c.bytes += len(e.body)
	for c.order.Len() > maxEntries || c.bytes > maxBytes {
		c.remove(c.order.Back())
	}
}

func (c *cache) remove(el *list.Element) {
	e := c.order.Remove(el).(*entry)
	delete(c.items, e.key)
	c.bytes -= len(e.body)
}
