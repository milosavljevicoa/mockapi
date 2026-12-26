package store

import (
	"net/http"
	"time"
)

type Channel struct {
	Slug      string
	CreatedAt time.Time
}

// Request must not be modified after it is added to a Store.
type Request struct {
	ID           string
	ChannelSlug  string
	ReceivedAt   time.Time
	Method       string
	Path         string
	Query        map[string][]string
	Headers      http.Header
	Body         []byte
	ContentType  string
	BodySize     int
	ServedStatus int
	ServedBody   []byte
}

// RejectedRequest is an inbound call whose first path segment is not a valid
// slug. It must not be modified after it is added to a Store.
type RejectedRequest struct {
	ID          string
	ReceivedAt  time.Time
	Method      string
	Path        string
	ContentType string
	Body        []byte
}
