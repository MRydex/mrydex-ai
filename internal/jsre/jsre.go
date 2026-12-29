// Package jsre compiles regular expressions written in JavaScript syntax onto Go's engine.
//
// The rules of the hooks and of the review were born in JavaScript. The two engines differ in details that
// change what is detected: JavaScript's `\s` and `.` know Unicode spaces and line breaks, and the
// `i` option does not match ASCII letters with letters of other alphabets. This package translates the pattern so the
// rule detects the same in both. What Go's engine lacks (lookahead, lookbehind, backreferences) is not
// translated: Compile panics and that rule is written by hand where it is used.
package jsre

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// space is the content of JavaScript's `\s` class.
const space = `\t\n\x0b\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// IsSpace says whether r is a space for JavaScript's `\s`.
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// SpaceAt says whether a JavaScript space starts at text[i:].
func SpaceAt(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[i:])
	return IsSpace(r)
}

// TrimSpace removes JavaScript spaces from both ends, like String.prototype.trim.
func TrimSpace(text string) string { return strings.TrimFunc(text, IsSpace) }

// TrimRight removes JavaScript spaces from the end, like String.prototype.trimEnd.
func TrimRight(text string) string { return strings.TrimRightFunc(text, IsSpace) }

// LineNorm leaves `\n` as the only line ending without changing the text's length: a lone `\r` becomes `\n` and the
// separators U+2028 and U+2029 (three bytes) become three `\n`. With the `m` option, JavaScript takes those four as line
// endings and Go only `\n`: the search runs on the normalized text and the indices are valid for the original.
func LineNorm(text string) string {
	if !strings.ContainsAny(text, "\r\u2028\u2029") {
		return text
	}
	out := []byte(text)
	for i := 0; i < len(out); i++ {
		switch {
		case out[i] == '\r' && (i+1 >= len(out) || out[i+1] != '\n'):
			out[i] = '\n'
		case out[i] == 0xe2 && i+2 < len(out) && out[i+1] == 0x80 && (out[i+2] == 0xa8 || out[i+2] == 0xa9):
			out[i], out[i+1], out[i+2] = '\n', '\n', '\n'
			i += 2
		}
	}
	return string(out)
}

// Compile translates a JavaScript pattern. flags accepts `i` and `m`; the global search is decided by the caller.
func Compile(pattern, flags string) *regexp.Regexp {
	translated, err := translate(pattern, strings.Contains(flags, "i"), strings.Contains(flags, "m"))
	if err != nil {
		panic(fmt.Sprintf("jsre: %v in /%s/%s", err, pattern, flags))
	}
	return regexp.MustCompile(translated)
}

// Fold returns the pattern that joins the two cases of a letter, like JavaScript's `i` option without `u`.
func fold(r rune) (rune, rune, bool) {
	lower, upper := unicode.ToLower(r), unicode.ToUpper(r)
	if lower == upper {
		return r, r, false
	}
	// JavaScript does not match an ASCII letter with a non-ASCII one (k with the Kelvin sign, s with the long s)
	if (lower < 0x80) != (upper < 0x80) {
		return r, r, false
	}
	return lower, upper, true
}

func isLower(r rune) bool { return r >= 'a' && r <= 'z' }
func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }

func translate(pattern string, ignoreCase, multiline bool) (string, error) {
	var b strings.Builder
	runes := []rune(pattern)
	inClass := false
	classStart := 0
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' {
			if i+1 >= len(runes) {
				return "", fmt.Errorf("trailing backslash")
			}
			next := runes[i+1]
			i++
			switch next {
			case 's':
				if inClass {
					b.WriteString(space)
				} else {
					b.WriteString("[" + space + "]")
				}
			case 'S':
				if inClass {
					return "", fmt.Errorf(`\S inside a class`)
				}
				b.WriteString("[^" + space + "]")
			case '/':
				b.WriteByte('/')
			case 'u':
				if i+4 >= len(runes) {
					return "", fmt.Errorf(`incomplete \u`)
				}
				b.WriteString(`\x{` + string(runes[i+1:i+5]) + `}`)
				i += 4
			case 'x':
				if i+2 >= len(runes) {
					return "", fmt.Errorf(`incomplete \x`)
				}
				b.WriteString(`\x` + string(runes[i+1:i+3]))
				i += 2
			case 'p', 'P':
				end := i
				for end < len(runes) && runes[end] != '}' {
					end++
				}
				if end >= len(runes) {
					return "", fmt.Errorf(`incomplete \p`)
				}
				b.WriteString(`\` + string(runes[i:end+1]))
				i = end
			case 'd', 'D', 'w', 'W', 'b', 'B', 't', 'n', 'r', 'f', 'v':
				if next == 'v' {
					b.WriteString(`\x0b`)
				} else {
					b.WriteString(`\` + string(next))
				}
			default:
				if next >= '0' && next <= '9' {
					return "", fmt.Errorf("reference to a group")
				}
				if unicode.IsLetter(next) {
					return "", fmt.Errorf(`escape \%c has no translation`, next)
				}
				b.WriteString(`\` + string(next))
			}
			continue
		}
		if inClass {
			if r == ']' {
				inClass = false
				b.WriteByte(']')
				continue
			}
			// A range of single-case ASCII letters adds the other case's
			if ignoreCase && i+2 < len(runes) && runes[i+1] == '-' && runes[i+2] != ']' {
				from, to := r, runes[i+2]
				b.WriteString(string(from) + "-" + string(to))
				if isLower(from) && isLower(to) {
					b.WriteString(string(unicode.ToUpper(from)) + "-" + string(unicode.ToUpper(to)))
				} else if isUpper(from) && isUpper(to) {
					b.WriteString(string(unicode.ToLower(from)) + "-" + string(unicode.ToLower(to)))
				}
				i += 2
				continue
			}
			if r == '[' {
				b.WriteString(`\[`)
				continue
			}
			if ignoreCase {
				if lower, upper, ok := fold(r); ok {
					b.WriteString(string(lower) + string(upper))
					continue
				}
			}
			if r == '^' && i == classStart+1 {
				b.WriteByte('^')
				continue
			}
			b.WriteString(string(r))
			continue
		}
		switch r {
		case '[':
			if i+5 < len(runes) && string(runes[i:i+6]) == `[\s\S]` {
				b.WriteString(`(?s:.)`)
				i += 5
				continue
			}
			inClass = true
			classStart = i
			b.WriteByte('[')
		case '(':
			if i+1 < len(runes) && runes[i+1] == '?' {
				if i+2 >= len(runes) || runes[i+2] != ':' {
					return "", fmt.Errorf("lookahead, lookbehind or named group")
				}
			}
			b.WriteByte('(')
		case '.':
			b.WriteString(`[^\n\r\x{2028}\x{2029}]`)
		case '^':
			if multiline {
				b.WriteString(`(?m:^)`)
			} else {
				b.WriteString(`\A`)
			}
		case '$':
			if multiline {
				b.WriteString(`(?m:$)`)
			} else {
				b.WriteString(`\z`)
			}
		default:
			if ignoreCase {
				if lower, upper, ok := fold(r); ok {
					b.WriteString("[" + string(lower) + string(upper) + "]")
					continue
				}
			}
			b.WriteString(string(r))
		}
	}
	if inClass {
		return "", fmt.Errorf("unclosed class")
	}
	return b.String(), nil
}

// ReplaceFirst replaces the first match, like String.prototype.replace with a regex without `g`.
// repl uses Go syntax (`${1}`).
func ReplaceFirst(re *regexp.Regexp, text, repl string) string {
	match := re.FindStringSubmatchIndex(text)
	if match == nil {
		return text
	}
	return text[:match[0]] + string(re.ExpandString(nil, repl, text, match)) + text[match[1]:]
}

// FoldPrefix says whether text starts with word, ignoring the case of ASCII letters. word is lowercase.
func FoldPrefix(text, word string) bool {
	if len(text) < len(word) {
		return false
	}
	for i := 0; i < len(word); i++ {
		c := text[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != word[i] {
			return false
		}
	}
	return true
}
