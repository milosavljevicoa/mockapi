package tui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/url"
	"strings"
)

const (
	jsonIndent = "  "

	// maxIndentedJSON limits the memory that a small body with extremely deep
	// nesting can take once it is indented.
	maxIndentedJSON = 16 << 20
)

// formatBody returns the pretty form of a body, already sanitised: indented
// JSON, form data as key-value pairs, and anything else as text. JSON objects
// and arrays are recognised whatever the content type says, because tools such
// as curl label them as form data by default.
func formatBody(contentType string, body []byte) (text string, isJSON bool) {
	if isJSONObjectOrArray(body) && indentedSize(body) <= maxIndentedJSON {
		var indented bytes.Buffer
		if err := json.Indent(&indented, bytes.TrimSpace(body), "", jsonIndent); err == nil {
			return sanitizeText(indented.String()), true
		}
	}
	if fields, ok := parseForm(contentType, body); ok {
		return renderFormFields(fields), false
	}
	return sanitizeText(string(body)), false
}

func isJSONObjectOrArray(body []byte) bool {
	body = bytes.TrimSpace(body)
	return len(body) > 0 && (body[0] == '{' || body[0] == '[') && json.Valid(body)
}

// indentedSize estimates the size of valid JSON after indenting.
func indentedSize(body []byte) int {
	size, depth := len(body), 0
	inString, escaped := false, false
	for _, c := range body {
		if inString {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == '"':
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			depth++
			size += depth * len(jsonIndent)
		case '}', ']':
			depth--
			size += depth * len(jsonIndent)
		case ',':
			size += depth * len(jsonIndent)
		}
	}
	return size
}

type formField struct{ name, value string }

// parseForm keeps the order in which the fields were sent.
func parseForm(contentType string, body []byte) ([]formField, bool) {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil {
		return nil, false
	}

	var fields []formField
	switch mediaType {
	case "application/x-www-form-urlencoded":
		fields, err = parseURLEncodedForm(string(body))
	case "multipart/form-data":
		fields, err = parseMultipartForm(body, params["boundary"])
	}
	return fields, err == nil && len(fields) > 0
}

// parseURLEncodedForm finds no fields in text without any "=", because curl
// labels plain text as form data too.
func parseURLEncodedForm(body string) ([]formField, error) {
	if !strings.Contains(body, "=") {
		return nil, nil
	}
	var fields []formField
	for pair := range strings.SplitSeq(strings.TrimSpace(body), "&") {
		if pair == "" {
			continue
		}
		rawName, rawValue, _ := strings.Cut(pair, "=")
		name, nameErr := url.QueryUnescape(rawName)
		value, valueErr := url.QueryUnescape(rawValue)
		if err := errors.Join(nameErr, valueErr); err != nil {
			return nil, err
		}
		fields = append(fields, formField{name, value})
	}
	return fields, nil
}

func parseMultipartForm(body []byte, boundary string) ([]formField, error) {
	var fields []formField
	parts := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := parts.NextPart()
		if errors.Is(err, io.EOF) {
			return fields, nil
		}
		if err != nil {
			return nil, err
		}
		content, err := io.ReadAll(part)
		if err != nil {
			return nil, err
		}
		value := string(content)
		if part.FileName() != "" {
			value = fmt.Sprintf("(file %q, %d bytes)", part.FileName(), len(content))
		}
		fields = append(fields, formField{part.FormName(), value})
	}
}

func renderFormFields(fields []formField) string {
	lines := make([]string, len(fields))
	for i, field := range fields {
		pair := sanitizeText(field.name + " = " + field.value)
		// Indented, so that a value with several lines cannot look like
		// several fields.
		lines[i] = strings.ReplaceAll(pair, "\n", "\n"+tabReplacement)
	}
	return strings.Join(lines, "\n")
}
