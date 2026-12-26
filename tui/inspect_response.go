package tui

import (
	"fmt"
	"net/http"

	"mockapi/server"
	"mockapi/store"
)

// responseContentType is what the server sends with every Served Response.
const responseContentType = "application/json"

// responseLines shows what the sender got, and what the next one would get.
func (m *Model) responseLines(request *store.Request, width int) []string {
	lines := []string{titleStyle.Render("Served Response")}
	lines = append(lines, m.renderResponse(request.ServedStatus, request.ServedBody, width)...)

	source := "Default Response"
	if m.store.HasResponseRule(request.ChannelSlug, request.Method, request.Path) {
		source = "Response Rule"
	}
	status, body := m.store.GetResponseRule(request.ChannelSlug, request.Method, request.Path)
	lines = append(lines, "", titleStyle.Render("Next matching call: "+source))
	return append(lines, m.renderResponse(status, server.ReceivableBody(request.Method, status, body), width)...)
}

func (m *Model) renderResponse(status int, body []byte, width int) []string {
	statusLine := fmt.Sprintf("%d %s", status, http.StatusText(status))
	lines := renderEach(statusStyle(status), wrapLines(statusLine, width))
	return append(lines, m.renderBody(responseContentType, body, width)...)
}
