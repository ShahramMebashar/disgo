package harness

import (
	"bytes"
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Setting is one site setting override.
type Setting struct {
	Name  string
	Value any
}

// Settings are a case's site setting overrides in file order: order matters
// when one setting validates against another (enable_github_logins needs
// github_client_id set first).
type Settings []Setting

// UnmarshalYAML reads a mapping, keeping its order.
func (s *Settings) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("settings: want a mapping, got line %d", n.Line)
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		var v any
		if err := n.Content[i+1].Decode(&v); err != nil {
			return err
		}
		*s = append(*s, Setting{Name: n.Content[i].Value, Value: v})
	}
	return nil
}

// MarshalJSON writes an object in order.
func (s Settings) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, kv := range s {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := json.Marshal(kv.Name)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(kv.Value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
