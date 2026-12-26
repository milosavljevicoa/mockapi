package store

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	maxRejectedRequests = 100

	minRuleStatus = 200
	maxRuleStatus = 599

	defaultResponseStatus = http.StatusOK
	defaultResponseBody   = "{}"
)

// ruleKey is the exact combination that a response rule applies to.
type ruleKey struct{ slug, method, path string }

type responseRule struct {
	status int
	body   []byte
}

// Store is a thread-safe in-memory store for channels and requests.
type Store struct {
	mu         sync.RWMutex
	channels   map[string]*Channel
	requests   []*Request
	rejected   []*RejectedRequest
	rules      map[ruleKey]responseRule
	requestCap int
	changes    chan struct{}
}

// New creates a new Store with the given global request capacity.
func New(requestCap int) *Store {
	return &Store{
		channels:   make(map[string]*Channel),
		rules:      make(map[ruleKey]responseRule),
		requestCap: requestCap,
		changes:    make(chan struct{}, 1),
	}
}

// Cap returns the maximum number of requests kept across all channels.
func (s *Store) Cap() int {
	return s.requestCap
}

// Changes signals that stored data has changed since the last receive. Several
// changes may collapse into one signal, so it supports a single consumer.
func (s *Store) Changes() <-chan struct{} {
	return s.changes
}

func (s *Store) signalChange() {
	select {
	case s.changes <- struct{}{}:
	default:
	}
}

// EnsureChannel creates a channel with the given slug unless it already exists.
func (s *Store) EnsureChannel(slug string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.channels[slug]; !ok {
		s.addChannel(slug)
	}
}

// CreateChannel creates a channel with the given slug. It returns an error if
// the slug already exists.
func (s *Store) CreateChannel(slug string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.channels[slug]; ok {
		return errors.New("channel already exists")
	}
	s.addChannel(slug)
	return nil
}

// addChannel must be called with the write lock held.
func (s *Store) addChannel(slug string) {
	s.channels[slug] = &Channel{Slug: slug, CreatedAt: time.Now().UTC()}
	s.signalChange()
}

// GetChannel returns the channel for the given slug.
func (s *Store) GetChannel(slug string) (*Channel, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ch, ok := s.channels[slug]
	return ch, ok
}

// ListChannels returns all channels sorted by most recently active (channel
// with the latest request first). Channels with no requests are sorted after
// active ones, among themselves by creation time descending.
func (s *Store) ListChannels() []*Channel {
	s.mu.RLock()
	defer s.mu.RUnlock()

	latestRequestAt := make(map[string]time.Time, len(s.channels))
	for _, r := range s.requests {
		if r.ReceivedAt.After(latestRequestAt[r.ChannelSlug]) {
			latestRequestAt[r.ChannelSlug] = r.ReceivedAt
		}
	}

	// A channel without requests has the zero time, which sorts after all others.
	return slices.SortedFunc(maps.Values(s.channels), func(a, b *Channel) int {
		return cmp.Or(
			latestRequestAt[b.Slug].Compare(latestRequestAt[a.Slug]),
			b.CreatedAt.Compare(a.CreatedAt),
		)
	})
}

// AddRequest appends a request to the global slice. If the global cap is
// exceeded, the globally oldest request is evicted first.
func (s *Store) AddRequest(r *Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = appendCapped(s.requests, r, s.requestCap)
	s.signalChange()
}

// AddRejected appends a rejected request, evicting the oldest one when the
// limit is reached. Rejected requests do not count toward the request cap.
func (s *Store) AddRejected(r *RejectedRequest) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.rejected = appendCapped(s.rejected, r, maxRejectedRequests)
	s.signalChange()
}

// appendCapped appends item, evicting the oldest item when limit is reached.
// A limit of zero or less means unlimited.
func appendCapped[T any](items []*T, item *T, limit int) []*T {
	if limit > 0 && len(items) >= limit {
		// Nil out the evicted pointer so the GC can reclaim it even though the
		// backing array is still reachable.
		items[0] = nil
		items = items[1:]
	}
	return append(items, item)
}

// ListRequests returns the requests of all channels, oldest first.
func (s *Store) ListRequests() []*Request {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.requests)
}

// ListRejected returns the rejected requests, oldest first.
func (s *Store) ListRejected() []*RejectedRequest {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return slices.Clone(s.rejected)
}

// GetRequests returns all requests for the given channel slug, newest first.
func (s *Store) GetRequests(slug string) []*Request {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var out []*Request
	for _, r := range s.requests {
		if r.ChannelSlug == slug {
			out = append(out, r)
		}
	}

	slices.Reverse(out)
	return out
}

// GetRequest returns a single request by channel slug and request ID.
func (s *Store) GetRequest(slug, id string) (*Request, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, r := range s.requests {
		if r.ChannelSlug == slug && r.ID == id {
			return r, true
		}
	}
	return nil, false
}

// ClearRequests removes all requests for the given channel slug.
func (s *Store) ClearRequests(slug string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	countBefore := len(s.requests)
	s.requests = slices.DeleteFunc(s.requests, func(r *Request) bool { return r.ChannelSlug == slug })
	if len(s.requests) < countBefore {
		s.signalChange()
	}
}

// HasResponseRule reports whether a rule is set for the given
// channel+method+path combination.
func (s *Store) HasResponseRule(slug, method, path string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.rules[ruleKey{slug, method, path}]
	return ok
}

// GetResponseRule returns the configured response for a channel+method+path
// combination, or the default response when no rule has been set.
func (s *Store) GetResponseRule(slug, method, path string) (int, []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if r, ok := s.rules[ruleKey{slug, method, path}]; ok {
		return r.status, slices.Clone(r.body)
	}
	return defaultResponseStatus, []byte(defaultResponseBody)
}

// SetResponseRule upserts a response rule for the given channel+method+path
// combination. It returns an error, and changes nothing, when the channel is
// not registered, the status is out of range, or the body is not valid JSON.
func (s *Store) SetResponseRule(slug, method, path string, status int, body []byte) error {
	if status < minRuleStatus || status > maxRuleStatus {
		return fmt.Errorf("response status must be between %d and %d, got %d", minRuleStatus, maxRuleStatus, status)
	}
	if !json.Valid(body) {
		return errors.New("response body must be valid JSON")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.channels[slug]; !ok {
		return fmt.Errorf("channel %q not found", slug)
	}
	s.rules[ruleKey{slug, method, path}] = responseRule{status: status, body: slices.Clone(body)}
	s.signalChange()
	return nil
}

// DeleteResponseRule removes the rule for the given channel+method+path
// combination and reports whether one existed.
func (s *Store) DeleteResponseRule(slug, method, path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := ruleKey{slug, method, path}
	if _, ok := s.rules[key]; !ok {
		return false
	}
	delete(s.rules, key)
	s.signalChange()
	return true
}
