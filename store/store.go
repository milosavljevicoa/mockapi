package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"
	"time"
)

const (
	maxRejectedRequests = 100

	minRuleStatus = 200
	maxRuleStatus = 599
)

type responseRule struct {
	status int
	body   []byte
}

// Store is a thread-safe in-memory store for channels and requests.
type Store struct {
	mu       sync.RWMutex
	channels map[string]*Channel
	requests []*Request
	rejected []*RejectedRequest
	rules    map[string]*responseRule
	cap      int
	changes  chan struct{}
}

// New creates a new Store with the given global request capacity.
func New(cap int) *Store {
	return &Store{
		channels: make(map[string]*Channel),
		requests: make([]*Request, 0),
		rules:    make(map[string]*responseRule),
		cap:      cap,
		changes:  make(chan struct{}, 1),
	}
}

// Cap returns the maximum number of requests kept across all channels.
func (s *Store) Cap() int {
	return s.cap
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

// GetOrCreateChannel returns the channel for the given slug, creating it if
// it does not already exist. Thread-safe.
func (s *Store) GetOrCreateChannel(slug string) *Channel {
	// Optimistic read first.
	s.mu.RLock()
	ch, ok := s.channels[slug]
	s.mu.RUnlock()
	if ok {
		return ch
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// Double-check after acquiring write lock.
	if ch, ok = s.channels[slug]; ok {
		return ch
	}
	ch = &Channel{
		Slug:      slug,
		CreatedAt: time.Now().UTC(),
	}
	s.channels[slug] = ch
	s.signalChange()
	return ch
}

// CreateChannel explicitly creates a channel with the given slug.
// Returns an error if the slug already exists.
func (s *Store) CreateChannel(slug string) (*Channel, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.channels[slug]; ok {
		return nil, errors.New("channel already exists")
	}
	ch := &Channel{
		Slug:      slug,
		CreatedAt: time.Now().UTC(),
	}
	s.channels[slug] = ch
	s.signalChange()
	return ch, nil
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

	// Build a map of slug -> latest request time.
	latest := make(map[string]time.Time, len(s.channels))
	for _, r := range s.requests {
		if t, ok := latest[r.ChannelSlug]; !ok || r.ReceivedAt.After(t) {
			latest[r.ChannelSlug] = r.ReceivedAt
		}
	}

	channels := make([]*Channel, 0, len(s.channels))
	for _, ch := range s.channels {
		channels = append(channels, ch)
	}

	sort.Slice(channels, func(i, j int) bool {
		ti := latest[channels[i].Slug]
		tj := latest[channels[j].Slug]
		if ti.IsZero() && tj.IsZero() {
			// Both have no requests; sort by creation time descending.
			return channels[i].CreatedAt.After(channels[j].CreatedAt)
		}
		if ti.IsZero() {
			return false // i has no requests, j does — j wins
		}
		if tj.IsZero() {
			return true // i has requests, j doesn't — i wins
		}
		return ti.After(tj)
	})

	return channels
}

// AddRequest appends a request to the global slice. If the global cap is
// exceeded, the globally oldest request is evicted first.
func (s *Store) AddRequest(r *Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = appendCapped(s.requests, r, s.cap)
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

	// Reverse so newest is first (the global slice is oldest-first).
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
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

	out := s.requests[:0]
	for _, r := range s.requests {
		if r.ChannelSlug != slug {
			out = append(out, r)
		}
	}
	// Nil out the tail of the backing array so the GC can reclaim evicted
	// *Request pointers that are no longer reachable through s.requests.
	tail := s.requests[len(out):]
	if len(tail) == 0 {
		return
	}
	for i := range tail {
		tail[i] = nil
	}
	s.requests = out
	s.signalChange()
}

// ruleKey joins its parts with a null byte, which cannot appear in a slug or
// an HTTP method, so distinct combinations never collide.
func ruleKey(slug, method, path string) string {
	return slug + "\x00" + method + "\x00" + path
}

// HasResponseRule reports whether a rule is set for the given
// channel+method+path combination.
func (s *Store) HasResponseRule(slug, method, path string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.rules[ruleKey(slug, method, path)]
	return ok
}

// GetResponseRule returns the configured response for a channel+method+path
// combination. When no rule has been set it falls back to 200 with an empty
// JSON object so callers always get a usable response.
func (s *Store) GetResponseRule(slug, method, path string) (int, []byte) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if r, ok := s.rules[ruleKey(slug, method, path)]; ok {
		return r.status, slices.Clone(r.body)
	}
	return 200, []byte("{}")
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
	s.rules[ruleKey(slug, method, path)] = &responseRule{status: status, body: slices.Clone(body)}
	s.signalChange()
	return nil
}

// DeleteResponseRule removes the rule for the given channel+method+path
// combination and reports whether one existed.
func (s *Store) DeleteResponseRule(slug, method, path string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := ruleKey(slug, method, path)
	if _, ok := s.rules[key]; !ok {
		return false
	}
	delete(s.rules, key)
	s.signalChange()
	return true
}
