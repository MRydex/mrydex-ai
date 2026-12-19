// Package jsre compila expresiones regulares escritas con la sintaxis de JavaScript sobre el motor de Go.
//
// Las reglas de los hooks y de la revisión nacieron en JavaScript. Los dos motores difieren en detalles que
// cambian qué se detecta: `\s` y `.` de JavaScript conocen los espacios y saltos de línea de Unicode, y la
// opción `i` no une letras ASCII con letras de otros alfabetos. Este paquete traduce el patrón para que la
// regla detecte lo mismo en los dos. Lo que el motor de Go no tiene (lookahead, lookbehind, referencias) no se
// traduce: Compile entra en pánico y esa regla se escribe a mano donde se usa.
package jsre

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// space es el contenido de la clase `\s` de JavaScript.
const space = `\t\n\x0b\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// IsSpace dice si r es un espacio para `\s` de JavaScript.
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xa0, 0x1680, 0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff:
		return true
	}
	return r >= 0x2000 && r <= 0x200a
}

// SpaceAt dice si en text[i:] empieza un espacio de JavaScript.
func SpaceAt(text string, i int) bool {
	if i < 0 || i >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRuneInString(text[i:])
	return IsSpace(r)
}

// TrimSpace quita los espacios de JavaScript de las dos puntas, como String.prototype.trim.
func TrimSpace(text string) string { return strings.TrimFunc(text, IsSpace) }

// TrimRight quita los espacios de JavaScript del final, como String.prototype.trimEnd.
func TrimRight(text string) string { return strings.TrimRightFunc(text, IsSpace) }

// LineNorm deja `\n` como único fin de línea sin cambiar el largo del texto: un `\r` suelto pasa a `\n` y los
// separadores U+2028 y U+2029 (tres bytes) a tres `\n`. Con la opción `m`, JavaScript toma esos cuatro como fin
// de línea y Go solo `\n`: se busca sobre el texto normalizado y los índices valen para el original.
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

// Compile traduce un patrón de JavaScript. flags admite `i` y `m`; la búsqueda global la decide quien llama.
func Compile(pattern, flags string) *regexp.Regexp {
	translated, err := translate(pattern, strings.Contains(flags, "i"), strings.Contains(flags, "m"))
	if err != nil {
		panic(fmt.Sprintf("jsre: %v en /%s/%s", err, pattern, flags))
	}
	return regexp.MustCompile(translated)
}

// Fold devuelve el patrón que une las dos cajas de una letra, como la opción `i` de JavaScript sin `u`.
func fold(r rune) (rune, rune, bool) {
	lower, upper := unicode.ToLower(r), unicode.ToUpper(r)
	if lower == upper {
		return r, r, false
	}
	// JavaScript no une una letra ASCII con una que no lo es (k con el signo Kelvin, s con la s larga)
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
				return "", fmt.Errorf("barra invertida al final")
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
					return "", fmt.Errorf(`\S dentro de una clase`)
				}
				b.WriteString("[^" + space + "]")
			case '/':
				b.WriteByte('/')
			case 'u':
				if i+4 >= len(runes) {
					return "", fmt.Errorf(`\u incompleto`)
				}
				b.WriteString(`\x{` + string(runes[i+1:i+5]) + `}`)
				i += 4
			case 'x':
				if i+2 >= len(runes) {
					return "", fmt.Errorf(`\x incompleto`)
				}
				b.WriteString(`\x` + string(runes[i+1:i+3]))
				i += 2
			case 'p', 'P':
				end := i
				for end < len(runes) && runes[end] != '}' {
					end++
				}
				if end >= len(runes) {
					return "", fmt.Errorf(`\p incompleto`)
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
					return "", fmt.Errorf("referencia a un grupo")
				}
				if unicode.IsLetter(next) {
					return "", fmt.Errorf(`escape \%c sin traducción`, next)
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
			// Un rango de letras ASCII de una sola caja suma el de la otra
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
					return "", fmt.Errorf("lookahead, lookbehind o grupo con nombre")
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
		return "", fmt.Errorf("clase sin cerrar")
	}
	return b.String(), nil
}

// ReplaceFirst reemplaza la primera coincidencia, como String.prototype.replace con una regex sin `g`.
// repl usa la sintaxis de Go (`${1}`).
func ReplaceFirst(re *regexp.Regexp, text, repl string) string {
	match := re.FindStringSubmatchIndex(text)
	if match == nil {
		return text
	}
	return text[:match[0]] + string(re.ExpandString(nil, repl, text, match)) + text[match[1]:]
}

// FoldPrefix dice si text empieza con word sin distinguir mayúsculas de letras ASCII. word va en minúsculas.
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
