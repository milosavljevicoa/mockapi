package tui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHighlightJSONColoursTokensByKind(t *testing.T) {
	body := `{"key":"text","n":-1.5e3,"list":["item",true,{"inner":null}],"after":"{\"no\":1}"}`
	text, isJSON := formatBody("application/json", []byte(body))
	if !isJSON {
		t.Fatal("not recognised as JSON")
	}
	highlighted := strings.Join(highlightJSON(strings.Split(text, "\n")), "\n")

	for _, want := range []string{
		jsonKeyStyle.render(`"key"`),
		jsonStringStyle.render(`"text"`),
		jsonNumberStyle.render("-1.5e3"),
		jsonStringStyle.render(`"item"`),
		jsonKeywordStyle.render("true"),
		jsonKeyStyle.render(`"inner"`),
		jsonKeywordStyle.render("null"),
		jsonKeyStyle.render(`"after"`),
		jsonStringStyle.render(`"{\"no\":1}"`),
	} {
		if !strings.Contains(highlighted, want) {
			t.Errorf("no %q in:\n%q", want, highlighted)
		}
	}
}

func TestHighlightJSONContinuesWrappedStrings(t *testing.T) {
	got := highlightJSON([]string{`{"a": "one\`, `", two": `, `three"}`})
	want := []string{
		jsonPunctuationStyle.render("{") + jsonKeyStyle.render(`"a"`) + jsonPunctuationStyle.render(":") + " " + jsonStringStyle.render(`"one\`),
		jsonStringStyle.render(`", two"`) + jsonPunctuationStyle.render(":") + " ",
	}
	if !slices.Equal(got[:2], want) {
		t.Errorf("got  %q\nwant %q", got[:2], want)
	}
}

func TestHighlightJSONKeepsTheText(t *testing.T) {
	text, _ := formatBody("", []byte(`{"世界👩‍💻":["\\","\"",{},[],"`+strings.Repeat("long ", 50)+`"],"":-0}`))
	for width := 2; width < 40; width++ {
		lines := wrapLines(text, width)
		for i, line := range highlightJSON(lines) {
			if got := ansi.Strip(line); got != lines[i] {
				t.Errorf("width %d: got %q, want %q", width, got, lines[i])
			}
		}
	}
}

func BenchmarkHighlightJSON(b *testing.B) {
	body := "[" + strings.Repeat(`{"id":1234,"name":"some name"},`, 1<<20/31) + "0]"
	text, _ := formatBody("", []byte(body))
	lines := wrapLines(text, 80)
	for b.Loop() {
		highlightJSON(lines)
	}
}
