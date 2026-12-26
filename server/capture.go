package server

import (
	"crypto/rand"
	"io"
	"net/http"
	"strings"
	"time"

	"mockapi/store"
)

const (
	// ResponseContentType is sent with every response to a captured request.
	ResponseContentType = "application/json"

	// RejectedStatus answers a call without a valid slug.
	RejectedStatus = http.StatusBadRequest
)

// captureHandler records every inbound call in the store and answers it with
// the matching response rule or the default response.
func captureHandler(st *store.Store) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read request body", http.StatusInternalServerError)
			return
		}

		slug, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if err := store.ValidateSlug(slug); err != nil {
			st.AddRejected(newRejectedRequest(r, body))
			http.Error(w, "invalid channel slug: "+err.Error(), RejectedStatus)
			return
		}

		st.EnsureChannel(slug)
		status, responseBody := st.GetResponseRule(slug, r.Method, r.URL.Path)
		request := newRequest(r, slug, body)
		request.ServedStatus = status
		request.ServedBody = ReceivableBody(r.Method, status, responseBody)
		st.AddRequest(request)

		w.Header().Set("Content-Type", ResponseContentType)
		w.WriteHeader(status)
		// net/http drops the body where HTTP forbids one, and a sender that has
		// disconnected cannot be told about a failed write.
		_, _ = w.Write(responseBody)
	})
}

func newRequest(r *http.Request, slug string, body []byte) *store.Request {
	return &store.Request{
		ID:          rand.Text(),
		ChannelSlug: slug,
		ReceivedAt:  time.Now().UTC(),
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       r.URL.Query(),
		Headers:     r.Header.Clone(),
		Body:        body,
		ContentType: r.Header.Get("Content-Type"),
	}
}

func newRejectedRequest(r *http.Request, body []byte) *store.RejectedRequest {
	return &store.RejectedRequest{
		ID:          rand.Text(),
		ReceivedAt:  time.Now().UTC(),
		Method:      r.Method,
		Path:        r.URL.Path,
		ContentType: r.Header.Get("Content-Type"),
		Body:        body,
	}
}

// ReceivableBody returns the part of body that HTTP lets the sender receive in
// answer to a call with the given method.
func ReceivableBody(method string, status int, body []byte) []byte {
	if method == http.MethodHead || status == http.StatusNoContent || status == http.StatusNotModified {
		return nil
	}
	return body
}
