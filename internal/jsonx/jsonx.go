// Package jsonx reads and writes JSON keeping the order of the keys and the text of the numbers.
//
// The files the installer edits (settings.json, mcp.json, hooks.json) also belong to the person:
// with encoding/json over a map the keys would come out alphabetically sorted and the whole file would change
// shape. The output is that of JavaScript's JSON.stringify (same escapes, same indentation), so a file
// whose content does not change does not change in bytes either.
package jsonx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Number is a number exactly as it was written in the file.
type Number string

// Object is a JSON object with the keys in insertion order.
type Object struct {
	keys []string
	vals map[string]any
}

// NewObject returns an empty object.
func NewObject() *Object { return &Object{vals: map[string]any{}} }

// Obj builds an object with key, value pairs in that order.
func Obj(pairs ...any) *Object {
	o := NewObject()
	for i := 0; i+1 < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// Get returns the key's value and whether it exists.
func (o *Object) Get(key string) (any, bool) {
	if o == nil {
		return nil, false
	}
	v, ok := o.vals[key]
	return v, ok
}

// Value returns the key's value, or nil if it does not exist.
func (o *Object) Value(key string) any {
	v, _ := o.Get(key)
	return v
}

// Has says whether the key exists.
func (o *Object) Has(key string) bool {
	_, ok := o.Get(key)
	return ok
}

// Set puts the value. A key that was already there keeps its place.
func (o *Object) Set(key string, value any) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = value
}

// Delete removes the key.
func (o *Object) Delete(key string) {
	if o == nil {
		return
	}
	if _, ok := o.vals[key]; !ok {
		return
	}
	delete(o.vals, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i], o.keys[i+1:]...)
			break
		}
	}
}

// Keys returns the keys in order.
func (o *Object) Keys() []string {
	if o == nil {
		return nil
	}
	return append([]string(nil), o.keys...)
}

// Len returns the number of keys.
func (o *Object) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

// Object returns the key's object, or nil if it does not exist or is not an object.
func (o *Object) Object(key string) *Object {
	child, _ := o.Value(key).(*Object)
	return child
}

// Array returns the key's list and whether it is one.
func (o *Object) Array(key string) ([]any, bool) {
	list, ok := o.Value(key).([]any)
	return list, ok
}

// String returns the key's text, or "" if it does not exist or is not text.
func (o *Object) String(key string) string {
	text, _ := o.Value(key).(string)
	return text
}

// Bool returns whether the key is exactly true.
func (o *Object) Bool(key string) bool {
	value, _ := o.Value(key).(bool)
	return value
}

// Strings returns the texts of the key's list (what is not text is skipped).
func (o *Object) Strings(key string) []string { return Strings(o.Value(key)) }

// Strings returns the texts of a JSON list.
func Strings(value any) []string {
	list, _ := value.([]any)
	out := make([]string, 0, len(list))
	for _, item := range list {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}

// List converts texts into a JSON list.
func List(items []string) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}
	return out
}

// Clone deep-copies a JSON value.
func Clone(value any) any {
	switch v := value.(type) {
	case *Object:
		if v == nil {
			return v
		}
		out := NewObject()
		for _, key := range v.keys {
			out.Set(key, Clone(v.vals[key]))
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = Clone(item)
		}
		return out
	default:
		return value
	}
}

// Parse reads a strict JSON document (the same one JSON.parse accepts).
func Parse(text string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	value, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("there is content after the JSON document")
	}
	return value, nil
}

// ParseObject reads a document whose root has to be an object.
func ParseObject(text string) (*Object, error) {
	value, err := Parse(text)
	if err != nil {
		return nil, err
	}
	object, ok := value.(*Object)
	if !ok || object == nil {
		return nil, errors.New("the root of the JSON is not an object")
	}
	return object, nil
}

func parseValue(dec *json.Decoder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		switch t {
		case '{':
			object := NewObject()
			for dec.More() {
				keyToken, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, fmt.Errorf("unexpected key: %v", keyToken)
				}
				value, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				object.Set(key, value)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return object, nil
		case '[':
			list := []any{}
			for dec.More() {
				value, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				list = append(list, value)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return list, nil
		}
		return nil, fmt.Errorf("unexpected delimiter: %v", t)
	case json.Number:
		return Number(t), nil
	default:
		return token, nil // string, bool or nil
	}
}

// Pretty serializes with two-space indentation, like JSON.stringify(value, null, 2).
func Pretty(value any) string {
	var b strings.Builder
	write(&b, value, true, 0)
	return b.String()
}

// Compact serializes without spaces, like JSON.stringify(value).
func Compact(value any) string {
	var b strings.Builder
	write(&b, value, false, 0)
	return b.String()
}

// Quote returns the text as a JSON literal, the same as JSON.stringify of a string.
func Quote(text string) string {
	var b strings.Builder
	writeString(&b, text)
	return b.String()
}

func newline(b *strings.Builder, pretty bool, depth int) {
	if !pretty {
		return
	}
	b.WriteByte('\n')
	for i := 0; i < depth; i++ {
		b.WriteString("  ")
	}
}

func write(b *strings.Builder, value any, pretty bool, depth int) {
	switch v := value.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(v))
	case string:
		writeString(b, v)
	case Number:
		b.WriteString(string(v))
	case int:
		b.WriteString(strconv.Itoa(v))
	case int64:
		b.WriteString(strconv.FormatInt(v, 10))
	case []string:
		write(b, List(v), pretty, depth)
	case []any:
		if len(v) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				b.WriteByte(',')
			}
			newline(b, pretty, depth+1)
			write(b, item, pretty, depth+1)
		}
		newline(b, pretty, depth)
		b.WriteByte(']')
	case *Object:
		if v == nil {
			b.WriteString("null")
			return
		}
		if len(v.keys) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteByte('{')
		for i, key := range v.keys {
			if i > 0 {
				b.WriteByte(',')
			}
			newline(b, pretty, depth+1)
			writeString(b, key)
			b.WriteByte(':')
			if pretty {
				b.WriteByte(' ')
			}
			write(b, v.vals[key], pretty, depth+1)
		}
		newline(b, pretty, depth)
		b.WriteByte('}')
	default:
		panic(fmt.Sprintf("jsonx: unsupported type %T", value))
	}
}

const hex = "0123456789abcdef"

func writeString(b *strings.Builder, text string) {
	b.WriteByte('"')
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '"':
			b.WriteString(`\"`)
		case c == '\\':
			b.WriteString(`\\`)
		case c == '\n':
			b.WriteString(`\n`)
		case c == '\r':
			b.WriteString(`\r`)
		case c == '\t':
			b.WriteString(`\t`)
		case c == '\b':
			b.WriteString(`\b`)
		case c == '\f':
			b.WriteString(`\f`)
		case c < 0x20:
			b.WriteString(`\u00`)
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&0xf])
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
}
