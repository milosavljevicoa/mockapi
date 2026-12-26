package store

import (
	"fmt"
	"sync"
	"testing"
)

const testCap = 100

func newStoreWithChannel(t *testing.T, slug string) *Store {
	t.Helper()
	s := New(testCap)
	if _, err := s.CreateChannel(slug); err != nil {
		t.Fatal(err)
	}
	drainChanges(s)
	return s
}

func drainChanges(s *Store) {
	select {
	case <-s.Changes():
	default:
	}
}

func hasSignal(s *Store) bool {
	select {
	case <-s.Changes():
		return true
	default:
		return false
	}
}

func TestRejectedRequestsKeepLatest100OutsideTheCap(t *testing.T) {
	s := New(2)
	s.AddRequest(&Request{ID: "kept", ChannelSlug: "abc"})
	for i := range 103 {
		s.AddRejected(&RejectedRequest{ID: fmt.Sprint(i)})
	}

	rejected := s.ListRejected()
	if len(rejected) != 100 {
		t.Fatalf("got %d rejected requests, want 100", len(rejected))
	}
	if first, last := rejected[0].ID, rejected[99].ID; first != "3" || last != "102" {
		t.Errorf("got first %s and last %s, want 3 and 102", first, last)
	}
	if got := s.ListRequests(); len(got) != 1 || got[0].ID != "kept" {
		t.Errorf("rejected requests affected stored requests: %v", got)
	}
}

func TestListRequestsIsOldestFirstAcrossChannelsAndCapped(t *testing.T) {
	s := New(2)
	for i, slug := range []string{"aaa", "bbb", "aaa"} {
		s.AddRequest(&Request{ID: fmt.Sprint(i), ChannelSlug: slug})
	}

	got := s.ListRequests()
	if len(got) != 2 || got[0].ID != "1" || got[1].ID != "2" {
		t.Errorf("got %v, want requests 1 and 2", got)
	}
}

func TestListedRequestsSurviveLaterChanges(t *testing.T) {
	s := New(2)
	s.AddRequest(&Request{ID: "1", ChannelSlug: "aaa"})
	s.AddRequest(&Request{ID: "2", ChannelSlug: "bbb"})
	listed := s.ListRequests()

	s.ClearRequests("aaa")
	s.AddRequest(&Request{ID: "3", ChannelSlug: "bbb"})
	s.AddRequest(&Request{ID: "4", ChannelSlug: "bbb"})

	if listed[0] == nil || listed[0].ID != "1" || listed[1] == nil || listed[1].ID != "2" {
		t.Errorf("earlier list was changed: %v", listed)
	}
}

func TestSetResponseRuleRejectsInvalidInputAndChangesNothing(t *testing.T) {
	tests := []struct {
		name   string
		slug   string
		status int
		body   string
	}{
		{"unknown channel", "unknown", 200, `{}`},
		{"status below range", "abc", 199, `{}`},
		{"status above range", "abc", 600, `{}`},
		{"invalid JSON", "abc", 200, `{`},
		{"empty body", "abc", 200, ``},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStoreWithChannel(t, "abc")
			if err := s.SetResponseRule("abc", "GET", "/abc", 201, []byte(`{"original":true}`)); err != nil {
				t.Fatal(err)
			}
			drainChanges(s)

			if err := s.SetResponseRule(tt.slug, "GET", "/abc", tt.status, []byte(tt.body)); err == nil {
				t.Fatal("got no error")
			}

			status, body := s.GetResponseRule("abc", "GET", "/abc")
			if status != 201 || string(body) != `{"original":true}` {
				t.Errorf("existing rule changed to %d %s", status, body)
			}
			if s.HasResponseRule("unknown", "GET", "/abc") {
				t.Error("rule was created for an unknown channel")
			}
			if hasSignal(s) {
				t.Error("a rejected rule signalled a change")
			}
		})
	}
}

func TestSetResponseRuleAcceptsRangeLimits(t *testing.T) {
	s := newStoreWithChannel(t, "abc")
	for _, status := range []int{200, 599} {
		if err := s.SetResponseRule("abc", "GET", "/abc", status, []byte(`[]`)); err != nil {
			t.Errorf("status %d: %v", status, err)
		}
	}
}

func TestSetResponseRuleCopiesTheBody(t *testing.T) {
	s := newStoreWithChannel(t, "abc")
	body := []byte(`{"a":1}`)
	if err := s.SetResponseRule("abc", "GET", "/abc", 200, body); err != nil {
		t.Fatal(err)
	}
	body[0] = 'X'

	if _, got := s.GetResponseRule("abc", "GET", "/abc"); string(got) != `{"a":1}` {
		t.Errorf("stored body changed with the caller's slice: %s", got)
	}
}

func TestDeleteResponseRule(t *testing.T) {
	s := newStoreWithChannel(t, "abc")
	if s.DeleteResponseRule("abc", "GET", "/abc") {
		t.Error("deleting a missing rule reported true")
	}
	if err := s.SetResponseRule("abc", "GET", "/abc", 500, []byte(`[]`)); err != nil {
		t.Fatal(err)
	}
	if !s.HasResponseRule("abc", "GET", "/abc") {
		t.Error("rule is missing after it was set")
	}
	if s.HasResponseRule("abc", "POST", "/abc") || s.HasResponseRule("abc", "GET", "/abc/") {
		t.Error("rule matched another method or path")
	}

	if !s.DeleteResponseRule("abc", "GET", "/abc") {
		t.Error("deleting an existing rule reported false")
	}
	if s.HasResponseRule("abc", "GET", "/abc") {
		t.Error("rule still exists after it was deleted")
	}
	if status, body := s.GetResponseRule("abc", "GET", "/abc"); status != 200 || string(body) != "{}" {
		t.Errorf("got %d %s, want the default response", status, body)
	}
}

func TestClearRequestsKeepsRulesRejectedAndOtherChannels(t *testing.T) {
	s := newStoreWithChannel(t, "abc")
	if err := s.SetResponseRule("abc", "GET", "/abc", 500, []byte(`[]`)); err != nil {
		t.Fatal(err)
	}
	s.AddRequest(&Request{ID: "1", ChannelSlug: "abc"})
	s.AddRequest(&Request{ID: "2", ChannelSlug: "other"})
	s.AddRejected(&RejectedRequest{ID: "3"})

	s.ClearRequests("abc")

	if got := s.ListRequests(); len(got) != 1 || got[0].ID != "2" {
		t.Errorf("got %v, want only request 2", got)
	}
	if !s.HasResponseRule("abc", "GET", "/abc") {
		t.Error("the response rule was removed")
	}
	if len(s.ListRejected()) != 1 {
		t.Error("the rejected request was removed")
	}
}

func TestEveryChangeSignals(t *testing.T) {
	s := New(testCap)
	steps := []struct {
		name   string
		change func()
	}{
		{"GetOrCreateChannel", func() { s.GetOrCreateChannel("abc") }},
		{"CreateChannel", func() { _, _ = s.CreateChannel("def") }},
		{"AddRequest", func() { s.AddRequest(&Request{ChannelSlug: "abc"}) }},
		{"AddRejected", func() { s.AddRejected(&RejectedRequest{}) }},
		{"SetResponseRule", func() { _ = s.SetResponseRule("abc", "GET", "/abc", 200, []byte(`{}`)) }},
		{"DeleteResponseRule", func() { s.DeleteResponseRule("abc", "GET", "/abc") }},
		{"ClearRequests", func() { s.ClearRequests("abc") }},
	}
	for _, step := range steps {
		step.change()
		if !hasSignal(s) {
			t.Errorf("%s did not signal", step.name)
		}
		if hasSignal(s) {
			t.Errorf("%s signalled more than once", step.name)
		}
	}
}

func TestUnreadSignalNeverBlocks(t *testing.T) {
	s := New(testCap)
	var writers sync.WaitGroup
	for range 10 {
		writers.Add(1)
		go func() {
			defer writers.Done()
			for range 50 {
				s.AddRequest(&Request{ChannelSlug: "abc"})
				s.ListRequests()
			}
		}()
	}
	writers.Wait()

	if !hasSignal(s) {
		t.Error("no signal is pending")
	}
	if hasSignal(s) {
		t.Error("signals did not collapse into one")
	}
}
