// Package jsonx lee y escribe JSON conservando el orden de las claves y el texto de los números.
//
// Los archivos que edita el instalador (settings.json, mcp.json, hooks.json) también son de la persona:
// con encoding/json sobre un map las claves saldrían ordenadas alfabéticamente y el archivo entero cambiaría
// de forma. La salida es la de JSON.stringify de JavaScript (mismos escapes, misma sangría), así un archivo
// que no cambia de contenido tampoco cambia de bytes.
package jsonx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Number es un número tal como estaba escrito en el archivo.
type Number string

// Object es un objeto JSON con las claves en orden de inserción.
type Object struct {
	keys []string
	vals map[string]any
}

// NewObject devuelve un objeto vacío.
func NewObject() *Object { return &Object{vals: map[string]any{}} }

// Obj arma un objeto con pares clave, valor en ese orden.
func Obj(pairs ...any) *Object {
	o := NewObject()
	for i := 0; i+1 < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// Get devuelve el valor de la clave y si existe.
func (o *Object) Get(key string) (any, bool) {
	if o == nil {
		return nil, false
	}
	v, ok := o.vals[key]
	return v, ok
}

// Value devuelve el valor de la clave, o nil si no existe.
func (o *Object) Value(key string) any {
	v, _ := o.Get(key)
	return v
}

// Has dice si la clave existe.
func (o *Object) Has(key string) bool {
	_, ok := o.Get(key)
	return ok
}

// Set pone el valor. Una clave que ya estaba conserva su lugar.
func (o *Object) Set(key string, value any) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = value
}

// Delete quita la clave.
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

// Keys devuelve las claves en orden.
func (o *Object) Keys() []string {
	if o == nil {
		return nil
	}
	return append([]string(nil), o.keys...)
}

// Len devuelve la cantidad de claves.
func (o *Object) Len() int {
	if o == nil {
		return 0
	}
	return len(o.keys)
}

// Object devuelve el objeto de la clave, o nil si no existe o no es un objeto.
func (o *Object) Object(key string) *Object {
	child, _ := o.Value(key).(*Object)
	return child
}

// Array devuelve la lista de la clave y si lo es.
func (o *Object) Array(key string) ([]any, bool) {
	list, ok := o.Value(key).([]any)
	return list, ok
}

// String devuelve el texto de la clave, o "" si no existe o no es texto.
func (o *Object) String(key string) string {
	text, _ := o.Value(key).(string)
	return text
}

// Bool devuelve si la clave es exactamente true.
func (o *Object) Bool(key string) bool {
	value, _ := o.Value(key).(bool)
	return value
}

// Strings devuelve los textos de la lista de la clave (lo que no es texto se saltea).
func (o *Object) Strings(key string) []string { return Strings(o.Value(key)) }

// Strings devuelve los textos de una lista JSON.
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

// List convierte textos en una lista JSON.
func List(items []string) []any {
	out := make([]any, len(items))
	for i, item := range items {
		out[i] = item
	}
	return out
}

// Clone copia un valor JSON en profundidad.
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

// Parse lee un documento JSON estricto (el mismo que acepta JSON.parse).
func Parse(text string) (any, error) {
	dec := json.NewDecoder(strings.NewReader(text))
	dec.UseNumber()
	value, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("hay contenido después del documento JSON")
	}
	return value, nil
}

// ParseObject lee un documento cuya raíz tiene que ser un objeto.
func ParseObject(text string) (*Object, error) {
	value, err := Parse(text)
	if err != nil {
		return nil, err
	}
	object, ok := value.(*Object)
	if !ok || object == nil {
		return nil, errors.New("la raíz del JSON no es un objeto")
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
					return nil, fmt.Errorf("clave inesperada: %v", keyToken)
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
		return nil, fmt.Errorf("delimitador inesperado: %v", t)
	case json.Number:
		return Number(t), nil
	default:
		return token, nil // string, bool o nil
	}
}

// Pretty serializa con sangría de dos espacios, como JSON.stringify(value, null, 2).
func Pretty(value any) string {
	var b strings.Builder
	write(&b, value, true, 0)
	return b.String()
}

// Compact serializa sin espacios, como JSON.stringify(value).
func Compact(value any) string {
	var b strings.Builder
	write(&b, value, false, 0)
	return b.String()
}

// Quote devuelve el texto como literal JSON, igual que JSON.stringify de un string.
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
		panic(fmt.Sprintf("jsonx: tipo sin soporte %T", value))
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
