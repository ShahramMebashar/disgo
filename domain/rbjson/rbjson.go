// Package rbjson encodes JSON the way the reference's Ruby stack does:
// ordered objects (Ruby Hash insertion order), Float#to_s floats, and the
// two string escapers (ActiveSupport to_json and Oj/MultiJson.dump).
//
// Derived from Discourse (GPLv2) behaviour as observed through
// ActiveSupport::JSON and Oj; no reference source is copied.
package rbjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Float is a Ruby Float: it encodes as Float#to_s does (1.0, not 1).
type Float float64

// String is Float#to_s.
func (f Float) String() string {
	v := float64(f)
	switch {
	case math.IsInf(v, 1):
		return "Infinity"
	case math.IsInf(v, -1):
		return "-Infinity"
	case math.IsNaN(v):
		return "NaN"
	}
	if a := math.Abs(v); a != 0 && (a < 1e-4 || a >= 1e16) {
		s := strconv.FormatFloat(v, 'e', -1, 64)
		mant, exp, _ := strings.Cut(s, "e")
		if !strings.Contains(mant, ".") {
			mant += ".0"
		}
		return mant + "e" + exp
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// Raw is a value already encoded as JSON.
type Raw string

// Object is a JSON object that keeps insertion order, like a Ruby Hash.
type Object []Member

// Member is one key and value of an Object.
type Member struct {
	Key string
	Val any
}

// Set is Hash#[]=: a repeated key keeps its first position and takes the new value.
func (o *Object) Set(key string, val any) {
	for i := range *o {
		if (*o)[i].Key == key {
			(*o)[i].Val = val
			return
		}
	}
	*o = append(*o, Member{key, val})
}

// Encode writes v as Ruby does. escapeHTML is ActiveSupport's to_json
// (<, >, &); MultiJson.dump (Oj) leaves them as is.
func Encode(v any, escapeHTML bool) ([]byte, error) {
	var b bytes.Buffer
	if err := write(&b, v, escapeHTML); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func write(b *bytes.Buffer, v any, escapeHTML bool) error {
	switch v := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case int:
		b.WriteString(strconv.Itoa(v))
	case Float:
		b.WriteString(v.String())
	case string:
		writeString(b, v, escapeHTML)
	case Raw:
		b.WriteString(string(v))
	case Object:
		return writeObject(b, v, escapeHTML)
	default:
		return writeArray(b, v, escapeHTML)
	}
	return nil
}

func writeArray(b *bytes.Buffer, v any, escapeHTML bool) error {
	switch v := v.(type) {
	case []any:
		return writeSlice(b, v, escapeHTML)
	case []string:
		return writeSlice(b, v, escapeHTML)
	case []int64:
		return writeSlice(b, v, escapeHTML)
	case []Object:
		return writeSlice(b, v, escapeHTML)
	}
	return fmt.Errorf("rbjson: cannot encode %T", v)
}

func writeSlice[T any](b *bytes.Buffer, s []T, escapeHTML bool) error {
	b.WriteByte('[')
	for i, e := range s {
		if i > 0 {
			b.WriteByte(',')
		}
		if err := write(b, e, escapeHTML); err != nil {
			return err
		}
	}
	b.WriteByte(']')
	return nil
}

func writeObject(b *bytes.Buffer, o Object, escapeHTML bool) error {
	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		writeString(b, m.Key, escapeHTML)
		b.WriteByte(':')
		if err := write(b, m.Val, escapeHTML); err != nil {
			return err
		}
	}
	b.WriteByte('}')
	return nil
}

func writeString(b *bytes.Buffer, s string, escapeHTML bool) {
	if !needsEscape(s, escapeHTML) {
		b.WriteByte('"')
		b.WriteString(s)
		b.WriteByte('"')
		return
	}
	if escapeHTML {
		b.Write(goString(s, true))
		return
	}
	// Oj leaves U+2028 and U+2029 raw (verified against the reference
	// preload), so encode around them; Go's encoder always escapes them.
	b.WriteByte('"')
	for {
		i := strings.IndexAny(s, "\u2028\u2029")
		if i < 0 {
			break
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		seg := goString(s[:i], false)
		b.Write(seg[1 : len(seg)-1])
		b.WriteString(s[i : i+size])
		s = s[i+size:]
	}
	seg := goString(s, false)
	b.Write(seg[1:])
}

// needsEscape reports whether Go's encoder would change s: a control
// character, quote, backslash, invalid UTF-8, U+2028 or U+2029, or with
// escapeHTML one of <, > and &. Most strings are written as they are.
func needsEscape(s string, escapeHTML bool) bool {
	ascii := true
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c < 0x20 || c == '"' || c == '\\':
			return true
		case escapeHTML && (c == '<' || c == '>' || c == '&'):
			return true
		case c >= utf8.RuneSelf:
			ascii = false
		}
	}
	return !ascii && (!utf8.ValidString(s) || strings.ContainsAny(s, "\u2028\u2029"))
}

// goString is s as Go's encoder writes it, quotes included.
func goString(s string, escapeHTML bool) []byte {
	var tmp bytes.Buffer
	enc := json.NewEncoder(&tmp)
	enc.SetEscapeHTML(escapeHTML)
	_ = enc.Encode(s) // a string always encodes
	return bytes.TrimSuffix(tmp.Bytes(), []byte("\n"))
}

// Time is ActiveSupport's JSON encoding of a Time: ISO 8601 in UTC with
// milliseconds (truncated), "2006-01-02T15:04:05.000Z".
func Time(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }
