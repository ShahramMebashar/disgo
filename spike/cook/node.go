package cook

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

//go:embed node-host.mjs
var nodeHost []byte

// Node runs the bundle in a node sidecar speaking JSON lines (node-host.mjs).
type Node struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	w      *bufio.Writer
	r      *bufio.Reader
	bundle *Bundle
	host   string
	nextID int
}

type nodeResponse struct {
	ID     int      `json:"id"`
	OK     bool     `json:"ok"`
	HTML   string   `json:"html"`
	Error  string   `json:"error"`
	Misses []string `json:"misses"`
}

// NewNode starts `node node-host.mjs` and evaluates the bundle in it.
func NewNode(b *Bundle) (*Node, error) {
	f, err := os.CreateTemp("", "node-host-*.mjs")
	if err != nil {
		return nil, err
	}
	if _, err := f.Write(nodeHost); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	n := &Node{bundle: b, host: f.Name()}
	n.cmd = exec.Command("node", n.host)
	n.cmd.Stderr = os.Stderr
	if n.in, err = n.cmd.StdinPipe(); err != nil {
		return nil, err
	}
	out, err := n.cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := n.cmd.Start(); err != nil {
		return nil, fmt.Errorf("start node: %w", err)
	}
	n.w, n.r = bufio.NewWriterSize(n.in, 1<<20), bufio.NewReaderSize(out, 1<<20)
	scripts := append([]Script{{"prelude.js", b.PreludeJS()}, {"pretty-text.js", b.Core}}, b.Extras...)
	scripts = append(scripts, Script{"setup.js", b.SetupJS()})
	resp, err := n.roundTrip(map[string]any{"init": scripts})
	if err == nil && !resp.OK {
		err = errors.New(resp.Error)
	}
	if err != nil {
		_ = n.Close()
		return nil, fmt.Errorf("node init: %w", err)
	}
	return n, nil
}

func (n *Node) roundTrip(msg any) (nodeResponse, error) {
	var resp nodeResponse
	b, err := json.Marshal(msg)
	if err != nil {
		return resp, err
	}
	if _, err := n.w.Write(append(b, '\n')); err != nil {
		return resp, err
	}
	if err := n.w.Flush(); err != nil {
		return resp, err
	}
	line, err := n.r.ReadBytes('\n')
	if err != nil {
		return resp, fmt.Errorf("node read: %w", err)
	}
	return resp, json.Unmarshal(line, &resp)
}

// Name implements Engine.
func (n *Node) Name() string { return "node" }

// Cook implements Engine. The recorded helper calls travel with the request
// and are replayed inside the sidecar; misses come back and are recorded.
func (n *Node) Cook(raw string, opts map[string]any, helpers HelperReplay) (string, error) {
	o, err := n.bundle.OptionsJSON(opts)
	if err != nil {
		return "", err
	}
	n.nextID++
	calls := helpers.Calls()
	if calls == nil {
		calls = []HelperCall{}
	}
	resp, err := n.roundTrip(map[string]any{"id": n.nextID, "raw": raw, "opts": string(o), "calls": calls})
	if err != nil {
		return "", err
	}
	for _, m := range resp.Misses {
		helpers.RecordMiss(m)
	}
	if resp.ID != n.nextID {
		return "", fmt.Errorf("node: response id %d, want %d", resp.ID, n.nextID)
	}
	if resp.Error != "" {
		return "", errors.New(resp.Error)
	}
	return resp.HTML, nil
}

// Close implements Engine: it waits for node so its RSS counts as a child.
func (n *Node) Close() error {
	defer func() { _ = os.Remove(n.host) }()
	if n.in != nil {
		_ = n.in.Close()
	}
	if n.cmd == nil || n.cmd.Process == nil {
		return nil
	}
	return n.cmd.Wait()
}
