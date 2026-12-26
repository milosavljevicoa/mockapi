package server

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"

	"mockapi/store"
)

const testCap = 100

func startServer(t *testing.T) (*store.Store, string) {
	t.Helper()
	st := store.New(testCap)
	srv := New(st)
	port := freePort(t)
	mustStart(t, srv, port)
	return st, baseURL(port)
}

func call(t *testing.T, method, url, body string) (status int, responseBody string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	received, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(received)
}

func setRule(t *testing.T, st *store.Store, method, path string, status int, body string) {
	t.Helper()
	st.GetOrCreateChannel("abc")
	if err := st.SetResponseRule("abc", method, path, status, []byte(body)); err != nil {
		t.Fatal(err)
	}
}

func TestCaptureStoresTheRequest(t *testing.T) {
	st, url := startServer(t)

	if status, body := call(t, "POST", url+"/abc//x?q=1", "hello"); status != 200 || body != "{}" {
		t.Errorf("got %d %s, want the default response", status, body)
	}

	requests := st.ListRequests()
	if len(requests) != 1 {
		t.Fatalf("got %d requests, want 1", len(requests))
	}
	got := requests[0]
	if got.ID == "" || got.ReceivedAt.IsZero() {
		t.Errorf("ID or time is missing: %+v", got)
	}
	if got.ChannelSlug != "abc" || got.Method != "POST" || got.Path != "/abc//x" || got.Query["q"][0] != "1" {
		t.Errorf("unexpected request: %+v", got)
	}
	if string(got.Body) != "hello" || got.BodySize != 5 || got.ContentType != "text/plain" || got.Headers.Get("Content-Type") != "text/plain" {
		t.Errorf("unexpected content: %+v", got)
	}
	if _, ok := st.GetChannel("abc"); !ok {
		t.Error("the channel was not created")
	}
}

func TestServedResponseSurvivesRuleChanges(t *testing.T) {
	st, url := startServer(t)
	setRule(t, st, "GET", "/abc", 201, `{"v":1}`)
	call(t, "GET", url+"/abc", "")

	setRule(t, st, "GET", "/abc", 500, `{"v":2}`)
	st.DeleteResponseRule("abc", "GET", "/abc")

	got := st.ListRequests()[0]
	if got.ServedStatus != 201 || string(got.ServedBody) != `{"v":1}` {
		t.Errorf("got %d %s, want the response that was sent", got.ServedStatus, got.ServedBody)
	}
}

func TestServedBodyIsWhatTheSenderReceives(t *testing.T) {
	tests := []struct {
		method   string
		status   int
		wantBody string
	}{
		{"GET", 200, `{"a":1}`},
		{"GET", 404, `{"a":1}`},
		{"HEAD", 200, ""},
		{"GET", 204, ""},
		{"GET", 304, ""},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.method, tt.status), func(t *testing.T) {
			st, url := startServer(t)
			setRule(t, st, tt.method, "/abc", tt.status, `{"a":1}`)

			status, received := call(t, tt.method, url+"/abc", "")
			if status != tt.status || received != tt.wantBody {
				t.Errorf("sender received %d %q, want %d %q", status, received, tt.status, tt.wantBody)
			}
			got := st.ListRequests()[0]
			if got.ServedStatus != status || string(got.ServedBody) != received {
				t.Errorf("stored %d %q, but sender received %d %q", got.ServedStatus, got.ServedBody, status, received)
			}
		})
	}
}

func TestDeletedRuleRestoresDefaultResponse(t *testing.T) {
	st, url := startServer(t)
	setRule(t, st, "GET", "/abc", 503, `[]`)
	if status, _ := call(t, "GET", url+"/abc", ""); status != 503 {
		t.Fatalf("got %d, want 503", status)
	}

	st.DeleteResponseRule("abc", "GET", "/abc")

	if status, body := call(t, "GET", url+"/abc", ""); status != 200 || body != "{}" {
		t.Errorf("got %d %s, want the default response", status, body)
	}
}

func TestInvalidSlugIsRecordedAsRejected(t *testing.T) {
	for _, path := range []string{"/", "/_/x", "/AB/cd", "//abc"} {
		t.Run(path, func(t *testing.T) {
			st, url := startServer(t)
			body := strings.Repeat("x", 1<<20)

			if status, _ := call(t, "POST", url+path, body); status != 400 {
				t.Errorf("got %d, want 400", status)
			}

			rejected := st.ListRejected()
			if len(rejected) != 1 {
				t.Fatalf("got %d rejected requests, want 1", len(rejected))
			}
			got := rejected[0]
			if got.ID == "" || got.ReceivedAt.IsZero() || got.Method != "POST" || got.Path != path || got.ContentType != "text/plain" {
				t.Errorf("unexpected rejected request: %s %s %s", got.Method, got.Path, got.ContentType)
			}
			if !bytes.Equal(got.Body, []byte(body)) {
				t.Errorf("got %d body bytes, want %d", len(got.Body), len(body))
			}
			if len(st.ListChannels()) != 0 || len(st.ListRequests()) != 0 {
				t.Error("a rejected request created a channel or a request")
			}
		})
	}
}

func TestOptionsAsteriskIsRecordedAsRejected(t *testing.T) {
	st, url := startServer(t)
	conn, err := net.Dial("tcp", strings.TrimPrefix(url, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	fmt.Fprint(conn, "OPTIONS * HTTP/1.1\r\nHost: localhost\r\n\r\n")

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 400 || len(st.ListRejected()) != 1 {
		t.Errorf("got status %d and %d rejected requests, want 400 and 1", resp.StatusCode, len(st.ListRejected()))
	}
}

func TestConcurrentCaptureNeverExposesAnUnservedRequest(t *testing.T) {
	st, url := startServer(t)
	const senders, callsPerSender = 10, 20

	observerDone := make(chan struct{})
	stopObserver := make(chan struct{})
	go func() {
		defer close(observerDone)
		for {
			for _, r := range st.ListRequests() {
				if r.ServedStatus != 200 || string(r.ServedBody) != "{}" {
					t.Errorf("visible request has served response %d %q", r.ServedStatus, r.ServedBody)
					return
				}
			}
			select {
			case <-stopObserver:
				return
			case <-st.Changes():
			}
		}
	}()

	var wg sync.WaitGroup
	for sender := range senders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range callsPerSender {
				resp, err := http.Post(fmt.Sprintf("%s/channel-%d", url, sender), "text/plain", strings.NewReader("x"))
				if err != nil {
					t.Error(err)
					return
				}
				_, _ = io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
		}()
	}
	wg.Wait()
	close(stopObserver)
	<-observerDone

	if got := len(st.ListRequests()); got != testCap {
		t.Errorf("got %d requests, want %d", got, testCap)
	}
	if got := len(st.ListChannels()); got != senders {
		t.Errorf("got %d channels, want %d", got, senders)
	}
}
