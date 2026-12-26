package tui

import (
	"strings"
	"testing"
)

const (
	formType      = "application/x-www-form-urlencoded"
	multipartType = "multipart/form-data; boundary=XX"
)

func TestFormatBody(t *testing.T) {
	for name, tt := range map[string]struct{ contentType, body, want string }{
		"JSON":                     {"application/json", `{"b":1,"a":[12345678901234567890]}`, "{\n  \"b\": 1,\n  \"a\": [\n    12345678901234567890\n  ]\n}"},
		"JSON without a type":      {"", `[1]`, "[\n  1\n]"},
		"JSON labelled as a form":  {formType, `{"a":"x&y=z"}`, "{\n  \"a\": \"x&y=z\"\n}"},
		"invalid JSON":             {"application/json", `{"a":`, `{"a":`},
		"form in the order sent":   {formType, "name=Ana+B&city=Novi%20Sad&name=C&flag", "name = Ana B\ncity = Novi Sad\nname = C\nflag = "},
		"form with charset":        {formType + "; charset=utf-8", "a=1", "a = 1"},
		"form value with newline":  {formType, "a=1%0Ab+%3D+2", "a = 1\n    b = 2"},
		"form with escape code":    {formType, "a=%1b[2J", "a = ␛[2J"},
		"invalid form":             {formType, "a=%zz", "a=%zz"},
		"text labelled as a form":  {formType, "hello & bye", "hello & bye"},
		"text":                     {"text/plain", "a=1&b=2", "a=1&b=2"},
		"hostile text":             {"text/plain", "\x1b]52;c;x\x07", "␛]52;c;x␇"},
		"hostile JSON":             {"application/json", "{\"a\":\"\u009b\xff\"}", "{\n  \"a\": \"\ufffd\ufffd\"\n}"},
		"binary":                   {"application/octet-stream", "\x00\xff", "␀\ufffd"},
		"multipart":                {multipartType, "--XX\r\nContent-Disposition: form-data; name=\"a\"\r\n\r\n1\r\n--XX\r\nContent-Disposition: form-data; name=\"f\"; filename=\"x.png\"\r\n\r\n\x00\x01\r\n--XX--\r\n", "a = 1\nf = (file \"x.png\", 2 bytes)"},
		"multipart, broken":        {multipartType, "--XX\r\nnonsense", "--XX\nnonsense"},
		"multipart, no boundary":   {"multipart/form-data", "hello", "hello"},
		"content type not a type":  {";;;", "a=1", "a=1"},
		"brackets inside a string": {"", `{"a":"[[\"{,"}`, "{\n  \"a\": \"[[\\\"{,\"\n}"},
	} {
		t.Run(name, func(t *testing.T) {
			if got, _ := formatBody(tt.contentType, []byte(tt.body)); got != tt.want {
				t.Errorf("got  %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestDeeplyNestedJSONIsNotExpanded(t *testing.T) {
	const depth = 9000
	body := strings.Repeat("[", depth) + strings.Repeat("]", depth)
	if got, _ := formatBody("application/json", []byte(body)); got != body {
		t.Errorf("a %d byte body became %d bytes", len(body), len(got))
	}
}
