package tui

import (
	"testing"
	"unicode/utf8"
)

func TestSanitizeText(t *testing.T) {
	for name, tt := range map[string]struct{ in, want string }{
		"plain and wide text": {"héllo 世界 👩‍💻", "héllo 世界 👩‍💻"},
		"newlines":            {"a\nb\r\nc", "a\nb\nc"},
		"lone return":         {"safe\revil", "safe␍evil"},
		"tab":                 {"a\tb", "a    b"},
		"color sequence":      {"\x1b[31mred\x1b[0m", "␛[31mred␛[0m"},
		"clipboard sequence":  {"\x1b]52;c;ZXZpbA==\x07", "␛]52;c;ZXZpbA==␇"},
		"null and delete":     {"\x00\x7f", "␀␡"},
		"C1 sequence":         {"\u009b31m", "\ufffd31m"},
		"raw C1 byte":         {"\x9b31m", "\ufffd31m"},
		"invalid UTF-8":       {"a\xff\xc3(b", "a\ufffd\ufffd(b"},
		"bidi override":       {"a\u202eb\u2028c", "a\ufffdb\ufffdc"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := sanitizeText(tt.in); got != tt.want {
				t.Errorf("sanitizeText(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func FuzzSanitizeText(f *testing.F) {
	f.Add("\x1b[31m\xff\t\r\n")
	f.Fuzz(func(t *testing.T, in string) {
		got := sanitizeText(in)
		if !utf8.ValidString(got) {
			t.Errorf("sanitizeText(%q) is not valid UTF-8", in)
		}
		for _, r := range got {
			if r != '\n' && (r < ' ' || r >= 0x7f && r <= 0x9f) {
				t.Errorf("sanitizeText(%q) keeps control character %U", in, r)
			}
		}
	})
}
