// Derived from Discourse config/initializers/004-message_bus.rb and the message_bus gem's Rack middleware and client (lib/message_bus/rack/middleware.rb, lib/message_bus/client.rb) (© Civilized Discourse Construction Kit, Inc. and Sam Saffron), licensed under GPLv2 (the gem: MIT). Ported to Go for Disgo; modified 2026-12-07.

// Package messagebus answers MessageBus polls (POST /message-bus/:client_id/poll)
// for anonymous clients. Nothing is published yet (M4): a poll reports the
// bus position of the channels the client asks about and then waits out the
// long poll.
package messagebus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"go.laravel.com/routing"

	"app/compat/request"
	"app/domain/rbjson"
	"app/services"
	store "app/store/messagebus"
)

const (
	basePath = "/message-bus/"
	maxBody  = 1 << 20
)

// Register adds the MessageBus route. The reference serves it in Rack
// middleware, before routing, for every method; it is a standard handler so
// it can stream, and it has no timeout because a poll stays open.
func Register(rt *routing.Router) {
	rt.Handle(basePath+"{path...}", http.HandlerFunc(poll)).Timeout(0)
}

// subscription is one channel and the last message id the client has seen.
type subscription struct {
	channel string
	lastID  int64
}

// poll ports MessageBus::Rack::Middleware#handle_request for a client the
// reference knows nothing about.
func poll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	clientID, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, basePath), "/")
	if clientID == "" {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, "not found")
		return
	}
	s, err := request.Settings(ctx)
	if err != nil {
		slog.ErrorContext(ctx, "loading settings for a MessageBus poll failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// setup_message_bus_env: anonymous pollers are refused while login is required.
	if s.Bool("login_required") {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "Invalid Access")
		return
	}
	setHeaders(w.Header(), services.From(ctx).BaseURL)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "OK")
		return
	}
	subs, err := subscriptions(ctx, r)
	if errors.Is(err, errTooManyParams) {
		w.Header().Del("Content-Type")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "reading a MessageBus poll failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	backlog, err := statusMessage(ctx, subs)
	if err != nil {
		slog.ErrorContext(ctx, "reading MessageBus positions failed", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	cfg := services.From(ctx)
	hold := cfg.LongPollingInterval
	whole := r.Header.Get("Dont-Chunk") != "" || r.ProtoMajor != 1 || r.ProtoMinor != 1
	if hold > 0 && (backlog == nil || !whole) { // the poll will be held open
		if !acquire(cfg.MessageBusMaxHeld) { // too many held polls: answer now, as Dont-Chunk would
			respondWhole(w, r, backlog, 0)
			return
		}
		defer release()
	}
	if whole {
		respondWhole(w, r, backlog, hold)
		return
	}
	respondChunked(w, r, backlog, hold)
}

// held counts the polls being held open.
var held atomic.Int64

// acquire takes a held-poll slot unless max are taken.
func acquire(max int64) bool {
	if held.Add(1) > max {
		held.Add(-1)
		return false
	}
	return true
}

func release() { held.Add(-1) }

// Held is the number of polls being held open.
func Held() int64 { return held.Load() }

// setHeaders are the middleware's headers plus the extra headers
// 004-message_bus.rb adds (CORS for the site's own origin).
func setHeaders(h http.Header, baseURL string) {
	h.Set("Cache-Control", "must-revalidate, private, max-age=0")
	h.Set("Content-Type", "application/json; charset=utf-8")
	h.Set("Pragma", "no-cache")
	h.Set("Expires", "0")
	h.Set("Access-Control-Allow-Origin", strings.TrimSuffix(baseURL, "/"))
	h.Set("Access-Control-Allow-Methods", "GET, POST")
	h.Set("Access-Control-Allow-Headers", "X-SILENCE-LOGGER, X-Shared-Session-Key, Dont-Chunk, Discourse-Present")
	h.Set("Access-Control-Max-Age", "7200")
}

// maxParams is Rack::QueryParser's params_limit: a body with more pairs
// is refused (the reference answers 500 with an empty body).
const maxParams = 4096

// errTooManyParams is Rack's QueryLimitError.
var errTooManyParams = errors.New("too many parameters")

// subscriptions reads the channel=last_id pairs, form-encoded or JSON, in
// request order; __seq is the client's connection sequence, unused here.
// A repeated channel keeps its first position and its last value (Rack's
// params). MessageBus::Client#subscribe: a blank id means the channel's
// last id, read for all such channels in one batch.
func subscriptions(ctx context.Context, r *http.Request) ([]subscription, error) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxBody))
	if err != nil {
		return nil, err
	}
	pairs, err := pairsOf(r.Header.Get("Content-Type"), body)
	if errors.Is(err, errTooManyParams) {
		return nil, err
	}
	if err != nil {
		return nil, nil //nolint:nilerr // Rack answers an unparsable body as no subscriptions
	}
	index := make(map[string]int, len(pairs))
	var subs []subscription
	var values []string
	for _, p := range pairs {
		if p[0] == "__seq" {
			continue
		}
		if i, ok := index[p[0]]; ok {
			values[i] = p[1]
			continue
		}
		index[p[0]] = len(subs)
		subs = append(subs, subscription{channel: p[0]})
		values = append(values, p[1])
	}
	var blank []int
	var channels []string
	for i, v := range values {
		subs[i].lastID = rubyToI(v)
		if v == "" {
			blank, channels = append(blank, i), append(channels, subs[i].channel)
		}
	}
	if len(blank) == 0 {
		return subs, nil
	}
	ids, err := store.LastIDs(ctx, channels...)
	if err != nil {
		return nil, err
	}
	for j, i := range blank {
		subs[i].lastID = ids[j]
	}
	return subs, nil
}

// pairsOf decodes a form body (Rack's request.POST, last value wins per key
// but the first position is kept) or a JSON object.
func pairsOf(contentType string, body []byte) ([][2]string, error) {
	if strings.Contains(contentType, "application/json") {
		return jsonPairs(body)
	}
	var pairs [][2]string
	for _, part := range strings.Split(string(body), "&") {
		if part == "" {
			continue
		}
		if len(pairs) == maxParams {
			return nil, errTooManyParams
		}
		k, v, _ := strings.Cut(part, "=")
		key, err := url.QueryUnescape(k)
		if err != nil {
			return nil, err
		}
		val, err := url.QueryUnescape(v)
		if err != nil {
			return nil, err
		}
		pairs = append(pairs, [2]string{key, val})
	}
	return pairs, nil
}

func jsonPairs(body []byte) ([][2]string, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, err
	}
	var pairs [][2]string
	for dec.More() {
		if len(pairs) == maxParams {
			return nil, errTooManyParams
		}
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		k, _ := t.(string)
		pairs = append(pairs, [2]string{k, jsonScalar(v)})
	}
	return pairs, nil
}

// jsonScalar is a JSON value as v.to_i reads it.
func jsonScalar(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatInt(int64(v), 10)
	}
	return "0"
}

// rubyToI is String#to_i.
func rubyToI(s string) int64 {
	s = strings.TrimLeft(s, " \t\n\r\f\v")
	end := 0
	for i, c := range s {
		if (c == '-' || c == '+') && i == 0 || c >= '0' && c <= '9' {
			end = i + 1
			continue
		}
		break
	}
	n, _ := strconv.ParseInt(s[:end], 10, 64)
	return n
}

// statusMessage is MessageBus::Client#backlog with an empty backlog: a
// /__status message with the bus position of every channel the client has
// no position for (-1) or is ahead on. A client behind the bus would get the
// missed messages; Disgo publishes none yet. Encoded with JSON.dump.
func statusMessage(ctx context.Context, subs []subscription) ([]byte, error) {
	channels := make([]string, len(subs))
	for i, s := range subs {
		channels[i] = s.channel
	}
	ids, err := store.LastIDs(ctx, channels...)
	if err != nil {
		return nil, err
	}
	var data rbjson.Object
	for i, s := range subs {
		if s.lastID == -1 || s.lastID > ids[i] {
			data = append(data, rbjson.Member{Key: s.channel, Val: ids[i]})
		}
	}
	if data == nil {
		return nil, nil
	}
	return rbjson.Encode([]rbjson.Object{{
		{Key: "global_id", Val: -1}, {Key: "message_id", Val: -1},
		{Key: "channel", Val: "/__status"}, {Key: "data", Val: data},
	}}, false)
}

// respondWhole answers without chunking: the backlog at once, else an empty
// array when the long poll ends (Client#write_and_close).
func respondWhole(w http.ResponseWriter, r *http.Request, backlog []byte, hold time.Duration) {
	if backlog == nil {
		wait(r.Context(), hold)
		backlog = []byte("[]")
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(backlog)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(backlog)
}

// respondChunked streams text/plain chunks, each an array followed by
// "\r\n|\r\n": the backlog or an empty array at once, then an empty array
// when the long poll ends.
func respondChunked(w http.ResponseWriter, r *http.Request, backlog []byte, hold time.Duration) {
	h := w.Header()
	h.Set("Content-Type", "text/plain; charset=utf-8")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	if backlog == nil {
		backlog = []byte("[]")
	}
	writeChunk(w, backlog)
	wait(r.Context(), hold)
	writeChunk(w, []byte("[]"))
}

// writeChunk is Client#write_chunk: a separator inside the data is doubled.
func writeChunk(w http.ResponseWriter, data []byte) {
	data = bytes.ReplaceAll(data, []byte("\r\n|\r\n"), []byte("\r\n||\r\n"))
	_, _ = w.Write(append(data, "\r\n|\r\n"...))
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

// wait holds the poll open for d, or until the client goes away.
func wait(ctx context.Context, d time.Duration) {
	if d <= 0 {
		return
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
	}
}
