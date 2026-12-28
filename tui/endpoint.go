package tui

import (
	"slices"
	"strings"

	"mockapi/store"
)

type endpoint struct{ slug, method, path string }

func endpointOf(r *store.Request) endpoint {
	return endpoint{slug: r.ChannelSlug, method: r.Method, path: r.Path}
}

func (e endpoint) label() string {
	return sanitizeLine(e.method + " " + e.path)
}

// shortLabel keeps a question or a notice from filling the screen, since the
// sender decides how long a path is.
func (e endpoint) shortLabel() string {
	const maxWidth = 100
	return shorten(e.label(), maxWidth)
}

// pathInChannel is the path without the Slug.
func (e endpoint) pathInChannel() string {
	path := strings.TrimPrefix(e.path, "/"+e.slug)
	if path == "" {
		return "/"
	}
	return path
}

// endpointGroup is an Endpoint with its History, which is never empty.
type endpointGroup struct {
	endpoint endpoint
	history  []*store.Request // newest first
}

func (g endpointGroup) oldest() *store.Request { return g.history[len(g.history)-1] }

// groupByEndpoint expects the newest Request first, and returns the Endpoint
// with the most recent Request first.
func groupByEndpoint(requests []*store.Request) []endpointGroup {
	var groups []endpointGroup
	indexes := make(map[endpoint]int)
	for _, r := range requests {
		e := endpointOf(r)
		index, exists := indexes[e]
		if !exists {
			index = len(groups)
			indexes[e] = index
			groups = append(groups, endpointGroup{endpoint: e})
		}
		groups[index].history = append(groups[index].history, r)
	}
	return groups
}

// historyOf returns the Requests of one Endpoint, in the order given.
func historyOf(requests []*store.Request, e endpoint) []*store.Request {
	var history []*store.Request
	for _, r := range requests {
		if endpointOf(r) == e {
			history = append(history, r)
		}
	}
	return history
}

func indexOfEndpoint(groups []endpointGroup, e endpoint) int {
	return slices.IndexFunc(groups, func(g endpointGroup) bool { return g.endpoint == e })
}

// seenRequests holds the ID of the newest Request that the user has seen of
// each Endpoint. It is never modified, because copies of a selection share it.
// Nothing is seen in a nil one.
type seenRequests struct {
	newestIDs map[endpoint]string
}

func allSeen(groups []endpointGroup) *seenRequests {
	newestIDs := make(map[endpoint]string, len(groups))
	for _, g := range groups {
		newestIDs[g.endpoint] = g.history[0].ID
	}
	return &seenRequests{newestIDs: newestIDs}
}

func (s *seenRequests) newestID(e endpoint) (id string, ok bool) {
	if s == nil {
		return "", false
	}
	id, ok = s.newestIDs[e]
	return id, ok
}

// with returns a copy in which everything up to r is seen. It keeps only the
// Endpoints in current, so that senders cannot make it grow without limit.
func (s *seenRequests) with(r *store.Request, current []endpointGroup) *seenRequests {
	newestIDs := make(map[endpoint]string, len(current))
	for _, g := range current {
		if id, ok := s.newestID(g.endpoint); ok {
			newestIDs[g.endpoint] = id
		}
	}
	newestIDs[endpointOf(r)] = r.ID
	return &seenRequests{newestIDs: newestIDs}
}

// newCount returns how many Requests arrived after the last one seen. The store
// removes the oldest Requests first, so if that one is gone, all others are newer.
func (s *seenRequests) newCount(g endpointGroup) int {
	id, ok := s.newestID(g.endpoint)
	if !ok {
		return len(g.history)
	}
	if index := indexOfRequest(g.history, id); index >= 0 {
		return index
	}
	return len(g.history)
}
