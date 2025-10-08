package unpacker

import (
	"errors"
	"testing"
)

func TestUnpackString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
		err      error
	}{
		{"a4bc2d5e", "aaaabccddddde", nil},
		{"abcd", "abcd", nil},
		{"", "", nil},
		{"aaaaaa", "aaaaaa", nil},
		{"a4aaaa為5", "aaaaaaaa為為為為為", nil},
		{"a0qwe\\45", "aqwe44444", nil},
		{"a4aaaaи5", "aaaaaaaaиииии", nil},
		{"qwe\\4\\5", "qwe45", nil},
		{"qwe\\45", "qwe44444", nil},
		{"\\\\\\44", "\\4444", nil},

		{"4aaaaaa", "", ErrFirstCharacter},
		{"a44aaaaa", "", ErrTwoDigits},
		{"abc\\", "", ErrEndsWithEscapeSymbol},
		{"45", "", ErrFirstCharacter},
		{"\\\\\\", "", ErrEndsWithEscapeSymbol},
	}

	for _, tt := range tests {
		got, err := UnpackString(tt.input)
		if !errors.Is(err, tt.err) {
			t.Errorf("UnpackString(%q) unexpected error = %v, wantErr = %v", tt.input, err, tt.err)
			continue
		}

		if got != tt.expected {
			t.Errorf("UnpackString(%q) = %q, want %q", tt.input, got, tt.expected)
		}
	}
}
