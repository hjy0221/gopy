package runtime

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// DecodeString decodes an unprefixed Python string literal.
func DecodeString(source string) (string, error) {
	if len(source) < 2 || (source[0] != '\'' && source[0] != '"') {
		return "", fmt.Errorf("invalid string literal")
	}
	delimiter := source[:1]
	if strings.HasPrefix(source, strings.Repeat(delimiter, 3)) {
		delimiter = strings.Repeat(delimiter, 3)
	}
	if len(source) < 2*len(delimiter) || !strings.HasSuffix(source, delimiter) {
		return "", fmt.Errorf("unterminated string literal")
	}
	body := source[len(delimiter) : len(source)-len(delimiter)]
	var result strings.Builder
	for i := 0; i < len(body); i++ {
		if body[i] != '\\' {
			result.WriteByte(body[i])
			continue
		}
		i++
		if i == len(body) {
			return "", fmt.Errorf("trailing backslash in string")
		}
		switch c := body[i]; c {
		case '\n': // Explicit line continuation.
		case '\\', '\'', '"':
			result.WriteByte(c)
		case 'n':
			result.WriteByte('\n')
		case 'r':
			result.WriteByte('\r')
		case 't':
			result.WriteByte('\t')
		case 'a':
			result.WriteByte('\a')
		case 'b':
			result.WriteByte('\b')
		case 'f':
			result.WriteByte('\f')
		case 'v':
			result.WriteByte('\v')
		case 'x', 'u', 'U':
			width := 2
			if c == 'u' {
				width = 4
			}
			if c == 'U' {
				width = 8
			}
			if i+width >= len(body) {
				return "", fmt.Errorf("incomplete string escape")
			}
			number, err := strconv.ParseUint(body[i+1:i+1+width], 16, 32)
			if err != nil {
				return "", fmt.Errorf("invalid string escape")
			}
			if c == 'x' {
				result.WriteRune(rune(number))
			} else {
				if !utf8.ValidRune(rune(number)) {
					return "", fmt.Errorf("unsupported Unicode escape")
				}
				result.WriteRune(rune(number))
			}
			i += width
		default:
			if c >= '0' && c <= '7' {
				end := i + 1
				for end < len(body) && end < i+3 && body[end] >= '0' && body[end] <= '7' {
					end++
				}
				number, _ := strconv.ParseUint(body[i:end], 8, 32)
				result.WriteRune(rune(number))
				i = end - 1
			} else {
				result.WriteByte('\\')
				result.WriteByte(c)
			}
		}
	}
	return result.String(), nil
}
