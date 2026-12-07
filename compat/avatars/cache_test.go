package avatars

import (
	"sync"
	"testing"
	"time"
)

// A loader that panics must not strand the callers waiting on it: they get a
// failure, and the panic does not escape the shared download.
func TestCacheReleasesWaitersWhenLoaderPanics(t *testing.T) {
	c := newCache()
	started, release := make(chan struct{}), make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, ok := c.get("k", func() ([]byte, bool) {
			close(started)
			<-release
			panic("boom")
		}); ok {
			t.Error("panicking loader reported success")
		}
	}()
	<-started
	waiter := make(chan bool)
	go func() {
		_, ok := c.get("k", func() ([]byte, bool) { return []byte("x"), true })
		waiter <- ok
	}()
	time.Sleep(10 * time.Millisecond) // let the waiter join the flight
	close(release)
	select {
	case ok := <-waiter:
		if ok {
			t.Error("waiter reported success")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waiter stranded")
	}
	wg.Wait()
}
