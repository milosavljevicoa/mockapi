package tui

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func assertFits(t *testing.T, line string, width int) {
	t.Helper()
	for _, method := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		if got := method.StringWidth(line); got > width {
			t.Errorf("%q is %d columns wide with method %d, want at most %d", line, got, method, width)
		}
	}
}

func TestOnlyEmojiSequencesAreSimplified(t *testing.T) {
	const text = "a\n世界 é 👩‍💻 👍🏽 ❤️ ❤️‍🔥 🎉 🇷🇸 क्षत्रिय น้ำ\nb"
	const want = "a\n世界 é 👩 👍 ❤ ❤ 🎉 🇷🇸 क्षत्रिय น้ำ\nb"
	if got := simplifyEmoji(text); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func FuzzTextFitsItsPane(f *testing.F) {
	for _, seed := range []string{"世界世界", "👩‍💻👩‍💻👩‍💻", "\x1b[31m\x9b\xff", "  a  b   ", "🇷🇸🇷", "क्षत्रिय", "e\u0301\u200d\ufe0f", "a\n\n b\n", "x\u070f00"} {
		f.Add(seed, 5)
	}
	f.Fuzz(func(t *testing.T, text string, width int) {
		if width < 2 || width > 300 {
			t.Skip()
		}
		sanitized := sanitizeText(text)
		lines := wrapLines(sanitized, width)
		for _, line := range lines {
			assertFits(t, line, width)
		}
		joined := strings.ReplaceAll(strings.Join(lines, ""), "\n", "")
		if want := strings.ReplaceAll(simplifyEmoji(sanitized), "\n", ""); joined != want {
			t.Errorf("wrapping %q changed it to %q", want, joined)
		}

		short := shorten(sanitizeLine(text), width)
		assertFits(t, short, width)
		if strings.Contains(short, "\n") || !utf8.ValidString(short) {
			t.Errorf("shorten returned %q", short)
		}
	})
}
