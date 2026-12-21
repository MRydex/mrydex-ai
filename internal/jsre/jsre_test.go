package jsre

import "testing"

// Las reglas de los hooks y de la revisión prueban la traducción con miles de textos (internal/hooks e
// internal/review, contra lo que detectaba JavaScript). Acá van las diferencias entre los dos motores, una por una.
func TestCompile(t *testing.T) {
	for _, each := range []struct {
		pattern, flags, text string
		want                 bool
	}{
		// `\s` de JavaScript conoce los espacios de Unicode; el de Go, solo los ASCII
		{`a\sb`, "", "a\u00a0b", true},
		{`a\sb`, "", "a\u2028b", true},
		{`a\sb`, "", "a\ufeffb", true},
		{`a\Sb`, "", "a\u00a0b", false},
		{`a[\s]b`, "", "a\u3000b", true},
		// `.` no cruza los fines de línea de JavaScript
		{`a.b`, "", "a\rb", false},
		{`a.b`, "", "a\u2028b", false},
		{`a.b`, "", "a\tb", true},
		// `i` sin `u` une solo las dos cajas de cada letra: K no es el signo Kelvin, ni s la s larga
		{`k`, "i", "K", true},
		{`k`, "i", "\u212a", false},
		{`s`, "i", "\u017f", false},
		{`[a-z]+`, "i", "ABC", true},
		// `^` y `$` con `m` miran cada línea
		{`^b$`, "m", "a\nb\nc", true},
		{`^b$`, "", "a\nb\nc", false},
		{`\d+\.\d+`, "", "v1.20", true},
		{`\bgo\b`, "", "a go b", true},
	} {
		if got := Compile(each.pattern, each.flags).MatchString(each.text); got != each.want {
			t.Errorf("/%s/%s sobre %q: %v", each.pattern, each.flags, each.text, got)
		}
	}
}

// Lo que el motor de Go no tiene no se traduce a medias: se avisa al compilar
func TestCompileRejectsWhatGoLacks(t *testing.T) {
	for _, pattern := range []string{`a(?=b)`, `a(?!b)`, `(?<=a)b`, `(?<!a)b`, `(a)\1`} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("/%s/ se compiló", pattern)
				}
			}()
			Compile(pattern, "")
		}()
	}
}

func TestText(t *testing.T) {
	if got := TrimSpace("\ufeff\u00a0 a b \u2029\n"); got != "a b" {
		t.Errorf("TrimSpace: %q", got)
	}
	if got := TrimRight(" a\u3000\r\n"); got != " a" {
		t.Errorf("TrimRight: %q", got)
	}
	if IsSpace('\u200b') || !IsSpace('\v') || !SpaceAt("a\u00a0", 1) || SpaceAt("ab", 1) {
		t.Error("IsSpace / SpaceAt")
	}
	// Mismo largo que el original: los índices de una búsqueda valen para los dos
	text := "a\rb\r\nc\u2028d\u2029e"
	if got := LineNorm(text); got != "a\nb\r\nc\n\n\nd\n\n\ne" || len(got) != len(text) {
		t.Errorf("LineNorm: %q", got)
	}
	if got := ReplaceFirst(Compile(`(\d)`, ""), "a1b2", "<${1}>"); got != "a<1>b2" {
		t.Errorf("ReplaceFirst: %q", got)
	}
	if !FoldPrefix("PASSWORD=x", "password") || FoldPrefix("pass", "password") || FoldPrefix("pa\u017fsword", "password") {
		t.Error("FoldPrefix")
	}
}
