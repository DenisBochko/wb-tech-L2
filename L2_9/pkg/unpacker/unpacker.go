package unpacker

import (
	"errors"
	"strconv"
	"strings"
	"unicode"
)

var (
	ErrFirstCharacter       = errors.New("first character cannot be a number")
	ErrTwoDigits            = errors.New("two digits cannot go in a row")
	ErrEndsWithEscapeSymbol = errors.New("string ends with escape symbol")
)

// UnpackString expands a string where characters can be followed by digits
// indicating repetition counts. It also supports escaping using '\'.
// Examples:
//
//	"a4bc2d5e" → "aaaabccddddde"
//	"qwe\\4\\5" → "qwe45"
//	"qwe\\45" → "qwe44444"
func UnpackString(str string) (string, error) {
	if str == "" {
		return "", nil
	}

	var (
		res      strings.Builder
		previous rune
	)

	var prevWasDigit bool // true if the previous rune was an unescaped digit (a repeat count)

	var escapeFlag bool // true if the next rune should be treated literally

	for i, r := range str {
		if escapeFlag {
			res.WriteRune(r)
			previous = r
			prevWasDigit = false
			escapeFlag = false

			continue
		}

		if r == '\\' {
			escapeFlag = true
			continue
		}

		if unicode.IsDigit(r) {
			if i == 0 {
				return "", ErrFirstCharacter
			}

			if prevWasDigit {
				return "", ErrTwoDigits
			}

			count, err := strconv.Atoi(string(r))
			if err != nil {
				return "", err
			}

			if count > 0 {
				res.WriteString(strings.Repeat(string(previous), count-1))
			}

			prevWasDigit = true
		} else {
			res.WriteRune(r)

			prevWasDigit = false
		}

		previous = r
	}

	if escapeFlag {
		return "", ErrEndsWithEscapeSymbol
	}

	return res.String(), nil
}
