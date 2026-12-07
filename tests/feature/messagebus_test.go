package feature_test

import (
	"testing"

	"go.laravel.com/redis"
	"go.laravel.com/webtest"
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
