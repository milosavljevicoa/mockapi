package server

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"mockapi/store"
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
			st.AddRejected(&store.RejectedRequest{
				ID:          newUUID(),
				ReceivedAt:  time.Now().UTC(),
				Method:      r.Method,
				Path:        r.URL.Path,
				ContentType: r.Header.Get("Content-Type"),
				Body:        body,
			})
			http.Error(w, "invalid channel slug: "+err.Error(), http.StatusBadRequest)
			return
		}

		st.GetOrCreateChannel(slug)
		status, responseBody := st.GetResponseRule(slug, r.Method, r.URL.Path)
		st.AddRequest(&store.Request{
			ID:           newUUID(),
			ChannelSlug:  slug,
			ReceivedAt:   time.Now().UTC(),
			Method:       r.Method,
			Path:         r.URL.Path,
			Query:        r.URL.Query(),
			Headers:      r.Header.Clone(),
			Body:         body,
			ContentType:  r.Header.Get("Content-Type"),
			BodySize:     len(body),
			ServedStatus: status,
			ServedBody:   ReceivableBody(r.Method, status, responseBody),
		})

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		// net/http drops the body where HTTP forbids one, and a sender that has
		// disconnected cannot be told about a failed write.
		_, _ = w.Write(responseBody)
	})
}

// ReceivableBody returns the part of body that HTTP lets the sender receive in
// answer to a call with the given method.
func ReceivableBody(method string, status int, body []byte) []byte {
	if method == http.MethodHead || status == http.StatusNoContent || status == http.StatusNotModified {
		return nil
	}
	return body
}

func newUUID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(fmt.Sprintf("crypto/rand.Read failed: %v", err))
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
