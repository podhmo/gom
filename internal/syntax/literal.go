package syntax

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DecodeString decodes a Gom string literal lexeme. A bare string
// text chunk (the text half of an interpolated string) is accepted
// too: both forms use the same escape rules.
func DecodeString(text string) (string, error) {
	if len(text) >= 2 && text[0] == '"' && text[len(text)-1] == '"' {
		text = text[1 : len(text)-1]
	}
	return decodeEscapes(text)
}

// DecodeChar decodes a Gom character literal lexeme to its code
// point. A bare single-rune text is accepted too.
func DecodeChar(text string) (rune, error) {
	if len(text) >= 2 && text[0] == '\'' && text[len(text)-1] == '\'' {
		text = text[1 : len(text)-1]
	}
	s, err := decodeEscapes(text)
	if err != nil {
		return 0, err
	}
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 || n != len(s) {
		return 0, fmt.Errorf("char literal is not a single code point")
	}
	return r, nil
}

// GoStringLiteral renders a Gom string literal lexeme as a valid Go
// string literal. Gom's escape set is not a subset of Go's (`\$`,
// `\0`, `\u{...}`), so the decoded value is quoted again instead of
// carrying the source spelling through.
func GoStringLiteral(text string) (string, error) {
	s, err := DecodeString(text)
	if err != nil {
		return "", err
	}
	return strconv.Quote(s), nil
}

// GoCharLiteral renders a Gom character literal lexeme as a valid Go
// rune literal.
func GoCharLiteral(text string) (string, error) {
	r, err := DecodeChar(text)
	if err != nil {
		return "", err
	}
	return strconv.QuoteRune(r), nil
}

// decodeEscapes decodes the escape sequences of grammar.ebnf:
// \n \t \r \0 \\ \' \" \$ \uXXXX \u{...}.
func decodeEscapes(s string) (string, error) {
	if !strings.ContainsRune(s, '\\') {
		return s, nil
	}
	var sb strings.Builder
	sb.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		if c != '\\' {
			sb.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(s) {
			return "", fmt.Errorf("dangling escape at end of literal")
		}
		switch e := s[i]; e {
		case 'n':
			sb.WriteByte('\n')
			i++
		case 't':
			sb.WriteByte('\t')
			i++
		case 'r':
			sb.WriteByte('\r')
			i++
		case '0':
			sb.WriteByte(0)
			i++
		case '\\':
			sb.WriteByte('\\')
			i++
		case '\'':
			sb.WriteByte('\'')
			i++
		case '"':
			sb.WriteByte('"')
			i++
		case '$':
			sb.WriteByte('$')
			i++
		case 'u':
			i++
			if i < len(s) && s[i] == '{' {
				end := strings.IndexByte(s[i:], '}')
				if end < 0 {
					return "", fmt.Errorf("unterminated \\u{...} escape")
				}
				r, err := parseHexRune(s[i+1 : i+end])
				if err != nil {
					return "", err
				}
				sb.WriteRune(r)
				i += end + 1
			} else {
				if i+4 > len(s) {
					return "", fmt.Errorf("truncated \\uXXXX escape")
				}
				r, err := parseHexRune(s[i : i+4])
				if err != nil {
					return "", err
				}
				sb.WriteRune(r)
				i += 4
			}
		default:
			return "", fmt.Errorf("unknown escape sequence \\%c", e)
		}
	}
	return sb.String(), nil
}

func parseHexRune(hex string) (rune, error) {
	n, err := strconv.ParseUint(hex, 16, 32)
	if err != nil || !utf8.ValidRune(rune(n)) {
		return 0, fmt.Errorf("invalid unicode escape")
	}
	return rune(n), nil
}
