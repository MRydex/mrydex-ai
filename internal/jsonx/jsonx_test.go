package jsonx

import (
	"encoding/json"
	"os"
	"testing"
)

// testdata/json.json: [texto, JSON.stringify(valor, null, 2), JSON.stringify(valor)] de JavaScript; los dos
// últimos son null si JSON.parse lo rechaza. Un settings.json tiene que salir igual que lo escribía Node.
func TestGolden(t *testing.T) {
	content, err := os.ReadFile("testdata/json.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases [][3]*string
	if err := json.Unmarshal(content, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 40 {
		t.Fatalf("solo %d casos", len(cases))
	}
	for _, each := range cases {
		text := *each[0]
		value, err := Parse(text)
		if each[1] == nil {
			if err == nil {
				t.Errorf("%q: JavaScript lo rechaza y acá se leyó como %s", text, Compact(value))
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		if got := Pretty(value); got != *each[1] {
			t.Errorf("Pretty(%q):\n  got  %q\n  want %q", text, got, *each[1])
		}
		if got := Compact(value); got != *each[2] {
			t.Errorf("Compact(%q):\n  got  %q\n  want %q", text, got, *each[2])
		}
		if copied := Compact(Clone(value)); copied != *each[2] {
			t.Errorf("Clone(%q): %q", text, copied)
		}
	}
}

func TestObject(t *testing.T) {
	object := Obj("b", "1", "a", Number("2"))
	object.Set("b", "3")
	object.Set("c", []any{true, nil})
	if got := Compact(object); got != `{"b":"3","a":2,"c":[true,null]}` {
		t.Errorf("una clave que ya estaba conserva su lugar: %s", got)
	}
	object.Delete("a")
	if got, keys := Compact(object), object.Keys(); got != `{"b":"3","c":[true,null]}` || len(keys) != 2 || object.Len() != 2 {
		t.Errorf("Delete: %s %v", got, keys)
	}
	var missing *Object
	if missing.Has("x") || missing.Len() != 0 || missing.String("x") != "" || missing.Object("x") != nil {
		t.Error("un objeto nil se lee como vacío")
	}
	if _, err := ParseObject(`[1]`); err == nil {
		t.Error("ParseObject acepta solo objetos")
	}
	if Quote("a\"b\n\u2028") != `"a\"b\n`+"\u2028"+`"` {
		t.Errorf("Quote: %s", Quote("a\"b\n\u2028"))
	}
}
