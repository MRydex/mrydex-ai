package jsre

import "testing"

// The rules of the hooks and of the review test the translation with thousands of texts (internal/hooks and
// internal/review, against what JavaScript detected). Here go the differences between the two engines, one by one.
func TestCompile(t *testing.T) {
	for _, each := range []struct {
		pattern, flags, text string
		want                 bool
	}{
		// JavaScript's `\s` knows Unicode spaces; Go's, only ASCII ones
		{`a\sb`, "", "a\u00a0b", true},
		{`a\sb`, "", "a\u2028b", true},
		{`a\sb`, "", "a\ufeffb", true},
		{`a\Sb`, "", "a\u00a0b", false},
		{`a[\s]b`, "", "a\u3000b", true},
		// `.` does not cross JavaScript line endings
		{`a.b`, "", "a\rb", false},
		{`a.b`, "", "a\u2028b", false},
		{`a.b`, "", "a\tb", true},
		// `i` without `u` joins only the two cases of each letter: K is not the Kelvin sign, nor s the long s
		{`k`, "i", "K", true},
		{`k`, "i", "\u212a", false},
		{`s`, "i", "\u017f", false},
		{`[a-z]+`, "i", "ABC", true},
		// `^` and `$` with `m` look at each line
		{`^b$`, "m", "a\nb\nc", true},
		{`^b$`, "", "a\nb\nc", false},
		{`\d+\.\d+`, "", "v1.20", true},
		{`\bgo\b`, "", "a go b", true},
	} {
		if got := Compile(each.pattern, each.flags).MatchString(each.text); got != each.want {
			t.Errorf("/%s/%s on %q: %v", each.pattern, each.flags, each.text, got)
		}
	}
}

// What Go's engine lacks is not half-translated: it is reported at compile time
func TestCompileRejectsWhatGoLacks(t *testing.T) {
	for _, pattern := range []string{`a(?=b)`, `a(?!b)`, `(?<=a)b`, `(?<!a)b`, `(a)\1`} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("/%s/ compiled", pattern)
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
	// Same length as the original: the indices of a search are valid for both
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
