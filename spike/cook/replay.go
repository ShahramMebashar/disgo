package cook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"
)

// HelperCall is one recorded __Ruby.<method> call and its result.
type HelperCall struct {
	Method string          `json:"method"`
	Args   json.RawMessage `json:"args"`
	Result json.RawMessage `json:"result"`
}

// HelperReplay answers __Ruby.<method>(args...) from an entry's recorded
// helper calls. Equal (canonical JSON) args return the recorded result; any
// other call is an error and is recorded as a fidelity miss. Copies share
// state.
type HelperReplay struct {
	calls []HelperCall
	st    *replayState
}

type replayState struct {
	mu      sync.Mutex
	answers map[string][]json.RawMessage
	misses  []string
}

// NewHelperReplay indexes calls by method and canonical args. Repeated
// equal calls are answered in recorded order; the last answer repeats.
func NewHelperReplay(calls []HelperCall) HelperReplay {
	st := &replayState{answers: map[string][]json.RawMessage{}}
	for _, c := range calls {
		k, err := replayKey(c.Method, c.Args)
		if err != nil {
			continue
		}
		res := c.Result
		if len(res) == 0 {
			res = json.RawMessage("null")
		}
		st.answers[k] = append(st.answers[k], res)
	}
	return HelperReplay{calls: calls, st: st}
}

// Calls returns the recorded calls (for engines that replay out of process).
func (h HelperReplay) Calls() []HelperCall { return h.calls }

// CallJSON answers method with argsJSON (a JSON array) and returns the
// recorded result as JSON.
func (h HelperReplay) CallJSON(method string, argsJSON []byte) (json.RawMessage, error) {
	if h.st == nil {
		h = NewHelperReplay(nil)
	}
	k, err := replayKey(method, argsJSON)
	if err != nil {
		return nil, err
	}
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	q := h.st.answers[k]
	if len(q) == 0 {
		h.st.misses = append(h.st.misses, k)
		return nil, fmt.Errorf("unrecorded helper call %s", k)
	}
	if len(q) > 1 {
		h.st.answers[k] = q[1:]
	}
	return q[0], nil
}

// RecordMiss records an unrecorded call reported by an out-of-process replay.
func (h HelperReplay) RecordMiss(key string) {
	if h.st == nil {
		return
	}
	h.st.mu.Lock()
	h.st.misses = append(h.st.misses, key)
	h.st.mu.Unlock()
}

// Misses lists the unrecorded calls seen so far as "method(args)".
func (h HelperReplay) Misses() []string {
	if h.st == nil {
		return nil
	}
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	return append([]string(nil), h.st.misses...)
}

// replayKey is method + "(" + canonical JSON of args + ")". Canonical JSON
// decodes numbers as float64 and sorts object keys.
func replayKey(method string, args []byte) (string, error) {
	if len(bytes.TrimSpace(args)) == 0 {
		args = []byte("[]")
	}
	var v any
	if err := json.Unmarshal(args, &v); err != nil {
		return "", fmt.Errorf("helper %s args: %w", method, err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	return method + "(" + string(bytes.TrimRight(buf.Bytes(), "\n")) + ")", nil
}
