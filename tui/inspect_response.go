package tui

import (
	"fmt"
	"net/http"

	"mockapi/server"
	"mockapi/store"
)

func (m *Model) servedResponseLines(request *store.Request, width int) []string {
	lines := []string{titleStyle.Render("Served Response")}
	return append(lines, m.renderResponse(request.ServedStatus, request.ServedBody, width)...)
}

func (m *Model) nextResponseLines(e endpoint, width int) []string {
	status, body := m.store.GetResponseRule(e.slug, e.method, e.path)
	response := nextResponse{
		hasRule: m.store.HasResponseRule(e.slug, e.method, e.path),
		status:  status,
		body:    server.ReceivableBody(e.method, status, body),
	}
	return m.inspect.layouts.nextLines(response, func() []string {
		source := "Default Response"
		if response.hasRule {
			source = "Response Rule"
		}
		lines := []string{""}
		lines = append(lines, renderEach(titleStyle, wrapWords("Next matching call: "+source, width))...)
		return append(lines, m.renderResponse(response.status, response.body, width)...)
	})
}

func (m *Model) renderResponse(status int, body []byte, width int) []string {
	statusLine := fmt.Sprintf("%d %s", status, http.StatusText(status))
	lines := renderEach(statusStyle(status), wrapLines(statusLine, width))
	return append(lines, m.renderBody(server.ResponseContentType, body, width)...)
}
