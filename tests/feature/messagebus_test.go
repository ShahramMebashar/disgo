package feature_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/redis"
	"go.laravel.com/webtest"

	"app/compat/messagebus"
	"app/tests"
)

func bodyIs(t *testing.T, r *webtest.Response, want string) {
	t.Helper()
	if r.Body != want {
		t.Errorf("body = %q, want %q", r.Body, want)
	}
}

const statusLatest = `[{"global_id":-1,"message_id":-1,"channel":"/__status","data":{"/latest":0,"/site/banner":7}}]`

// The anonymous Ember client's first poll (research §1d): channels it has no
// position for (-1) come back in a /__status message with the bus's last id
// (0 without a backlog); /topic/8=0 is already up to date. With Dont-Chunk
// the reply is that JSON array at once (message_bus Rack middleware).
// parity:route:GET /message-bus/poll
func TestMessageBusPollStatusFrame(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	if err := redis.From(ctx).Set(ctx, "__mb_backlog_id_n_/site/banner$|$default", "7", 0).Err(); err != nil {
		t.Fatal(err)
	}
	body := "%2Flatest=-1&%2Fsite%2Fbanner=-1&%2Ftopic%2F8=0&__seq=1"
	bodyIs(t, c.WithHeader("Dont-Chunk", "true").PostBody("/message-bus/abc123/poll", "application/x-www-form-urlencoded", []byte(body)).
		AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8").
		AssertHeader("Cache-Control", "must-revalidate, private, max-age=0").
		AssertHeader("Pragma", "no-cache").
		AssertHeader("Expires", "0").
		AssertHeader("Access-Control-Allow-Origin", "http://localhost").
		AssertHeader("Access-Control-Allow-Methods", "GET, POST").
		AssertHeader("Access-Control-Allow-Headers", "X-SILENCE-LOGGER, X-Shared-Session-Key, Dont-Chunk, Discourse-Present").
		AssertHeader("Access-Control-Max-Age", "7200"), statusLatest)

	// Chunked: each message array is a chunk ending in "\r\n|\r\n"; when the
	// long poll ends (at once in tests) an empty array closes the stream.
	bodyIs(t, c.PostBody("/message-bus/abc123/poll", "application/x-www-form-urlencoded", []byte(body)).
		AssertOK().
		AssertHeader("Content-Type", "text/plain; charset=utf-8").
		AssertHeader("X-Content-Type-Options", "nosniff"), statusLatest+"\r\n|\r\n[]\r\n|\r\n")

	// Nothing to report: an empty array.
	bodyIs(t, c.WithHeader("Dont-Chunk", "true").PostBody("/message-bus/abc123/poll", "application/x-www-form-urlencoded", []byte("%2Flatest=0")).
		AssertOK(), "[]")
	bodyIs(t, c.PostBody("/message-bus/abc123/poll", "application/x-www-form-urlencoded", []byte("%2Flatest=0")).
		AssertOK(), "[]\r\n|\r\n[]\r\n|\r\n")
}

// A client ahead of the bus is reset to the bus position through the status
// message; login_required refuses anonymous pollers.
func TestMessageBusPollAheadAndLoginRequired(t *testing.T) {
	c := siteTest(t)
	bodyIs(t, c.WithHeader("Dont-Chunk", "true").PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded", []byte("%2Ftopic%2F8=5")).
		AssertOK(), `[{"global_id":-1,"message_id":-1,"channel":"/__status","data":{"/topic/8":0}}]`)
	setSetting(t, c, "login_required", "t")
	bodyIs(t, c.PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded", []byte("%2Ftopic%2F8=5")).
		AssertStatus(403), "Invalid Access")
}

// Rack refuses a body with more than 4096 parameters: the reference answers
// 500 with an empty body.
func TestMessageBusPollTooManyChannels(t *testing.T) {
	c := siteTest(t)
	pairs := make([]string, 4097)
	for i := range pairs {
		pairs[i] = fmt.Sprintf("%%2Fc%d=0", i)
	}
	r := c.WithHeader("Dont-Chunk", "1").PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded",
		[]byte(strings.Join(pairs, "&"))).AssertStatus(500)
	bodyIs(t, r, "")
	c.WithHeader("Dont-Chunk", "1").PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded",
		[]byte(strings.Join(pairs[:4096], "&"))).AssertOK()
}

// Blank positions are read in one batch and a repeated channel keeps its
// first place with the last value (Rack's params, Client#subscribe).
func TestMessageBusPollBlankAndRepeatedChannels(t *testing.T) {
	c := siteTest(t)
	ctx := c.Context()
	if err := redis.From(ctx).Set(ctx, "__mb_backlog_id_n_/b$|$default", "3", 0).Err(); err != nil {
		t.Fatal(err)
	}
	bodyIs(t, c.WithHeader("Dont-Chunk", "1").PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded",
		[]byte("%2Fa=-1&%2Fb=&%2Fc=9&%2Fa=-1")).AssertOK(),
		`[{"global_id":-1,"message_id":-1,"channel":"/__status","data":{"/a":0,"/c":0}}]`)
}

// Beyond DISGO_MESSAGE_BUS_MAX_HELD held polls, a poll is answered at once
// as with Dont-Chunk instead of being held.
func TestMessageBusPollHeldCap(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"DISGO_LONG_POLLING_INTERVAL": "10000", "DISGO_MESSAGE_BUS_MAX_HELD": "0"}))
	start := time.Now()
	r := c.PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded", []byte("%2Fa=0")).AssertOK().
		AssertHeader("Content-Type", "application/json; charset=utf-8")
	bodyIs(t, r, "[]")
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("poll held %s past the cap", d)
	}
}

// A client that goes away during the long poll releases the held slot.
func TestMessageBusPollDisconnectReleases(t *testing.T) {
	c := tests.New(t, laraveltest.Env(map[string]string{"DISGO_LONG_POLLING_INTERVAL": "10000"}))
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	c.WithContext(func(c context.Context) context.Context {
		return ctxWithCancel(c, ctx)
	}).PostBody("/message-bus/x/poll", "application/x-www-form-urlencoded", []byte("%2Fa=0"))
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("poll outlived its client by %s", d)
	}
	deadline := time.Now().Add(2 * time.Second)
	for messagebus.Held() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%d polls still held after the client left", messagebus.Held())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ctxWithCancel is base cancelled when done is.
func ctxWithCancel(base, done context.Context) context.Context {
	ctx, cancel := context.WithCancel(base)
	go func() {
		select {
		case <-done.Done():
		case <-ctx.Done():
		}
		cancel()
	}()
	return ctx
}
