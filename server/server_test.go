package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"mockapi/store"
)

// freePort skips ports that another program holds on a loopback address only,
// because macOS still offers those as free.
func freePort(t *testing.T) int {
	t.Helper()
	for {
		l, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if checkNotShadowed(port) == nil {
			return port
		}
	}
}

func mustStart(t *testing.T, srv *Server, port int) {
	t.Helper()
	if err := srv.Start(port); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mustStop(t, srv) })
}

func mustStop(t *testing.T, srv *Server) {
	t.Helper()
	if err := srv.Stop(); err != nil {
		t.Errorf("Stop: %v", err)
	}
}

func baseURL(port int) string {
	return fmt.Sprintf("http://127.0.0.1:%d", port)
}

func assertPort(t *testing.T, srv *Server, wantPort int, wantRunning bool) {
	t.Helper()
	if port, running := srv.Port(); port != wantPort || running != wantRunning {
		t.Errorf("Port() = %d, %t, want %d, %t", port, running, wantPort, wantRunning)
	}
}

func assertReleased(t *testing.T, port int) {
	t.Helper()
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		t.Errorf("port %d was not released: %v", port, err)
		return
	}
	l.Close()
}

// openPartialCall sends a call whose body is incomplete, so the server keeps
// waiting for the rest of it.
func openPartialCall(t *testing.T, port int) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	// The server replies "100 Continue" only once the handler reads the body,
	// which proves that the call is in progress.
	fmt.Fprint(conn, "POST /abc HTTP/1.1\r\nHost: localhost\r\nExpect: 100-continue\r\nContent-Length: 4\r\n\r\n")
	interim := make([]byte, len("HTTP/1.1 100 Continue\r\n\r\n"))
	if _, err := io.ReadFull(conn, interim); err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(conn, "ab")
	return conn
}

func TestStartAcceptsConnectionsOnAllInterfaces(t *testing.T) {
	srv := New(store.New(testCap))
	port := freePort(t)
	mustStart(t, srv, port)
	assertPort(t, srv, port, true)

	addresses, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, address := range addresses {
		ip := address.(*net.IPNet).IP
		if ip.IsLinkLocalUnicast() {
			continue // Dialing these needs a zone.
		}
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip.String(), strconv.Itoa(port)), time.Second)
		if err != nil {
			t.Errorf("%s does not accept connections: %v", ip, err)
			continue
		}
		conn.Close()
	}
}

func TestStartMovesToANewPort(t *testing.T) {
	st := store.New(testCap)
	srv := New(st)
	oldPort, newPort := freePort(t), freePort(t)
	mustStart(t, srv, oldPort)
	call(t, "GET", baseURL(oldPort)+"/abc", "")

	mustStart(t, srv, newPort)

	assertPort(t, srv, newPort, true)
	assertReleased(t, oldPort)
	call(t, "GET", baseURL(newPort)+"/abc", "")
	if got := len(st.ListRequests()); got != 2 {
		t.Errorf("got %d requests, want 2", got)
	}
}

func TestStartOnATakenPortKeepsTheServerRunning(t *testing.T) {
	holders := []struct{ name, network, host string }{
		{"all interfaces", "tcp", ""},
		{"all IPv4 interfaces", "tcp4", "0.0.0.0"},
		{"IPv4 loopback", "tcp4", "127.0.0.1"},
		{"IPv6 loopback", "tcp6", "::1"},
	}
	for _, holder := range holders {
		t.Run(holder.name, func(t *testing.T) {
			taken, err := net.Listen(holder.network, net.JoinHostPort(holder.host, "0"))
			if err != nil {
				t.Skipf("cannot listen on %s: %v", holder.name, err)
			}
			defer taken.Close()
			takenPort := taken.Addr().(*net.TCPAddr).Port

			srv := New(store.New(testCap))
			if err := srv.Start(takenPort); err == nil {
				t.Error("starting a stopped server on a taken port returned no error")
			}
			assertPort(t, srv, 0, false)

			port := freePort(t)
			mustStart(t, srv, port)
			if err := srv.Start(takenPort); err == nil {
				t.Error("moving to a taken port returned no error")
			}
			assertPort(t, srv, port, true)
			if status, _ := call(t, "GET", baseURL(port)+"/abc", ""); status != 200 {
				t.Errorf("got %d from the old port, want 200", status)
			}
		})
	}
}

func TestStartOnTheCurrentPortDoesNothing(t *testing.T) {
	srv := New(store.New(testCap))
	port := freePort(t)
	mustStart(t, srv, port)
	before := srv.active.Load()

	mustStart(t, srv, port)

	if srv.active.Load() != before {
		t.Error("the server was restarted")
	}
	call(t, "GET", baseURL(port)+"/abc", "")
}

func TestStartRejectsPortsOutOfRange(t *testing.T) {
	srv := New(store.New(testCap))
	port := freePort(t)
	mustStart(t, srv, port)
	for _, invalid := range []int{-1, 0, 65536} {
		if err := srv.Start(invalid); err == nil {
			t.Errorf("port %d returned no error", invalid)
		}
	}
	assertPort(t, srv, port, true)
}

func TestStopReleasesThePortAndKeepsData(t *testing.T) {
	st := store.New(testCap)
	srv := New(st)
	mustStop(t, srv)

	port := freePort(t)
	mustStart(t, srv, port)
	call(t, "GET", baseURL(port)+"/abc", "")
	call(t, "GET", baseURL(port)+"/_/x", "")
	setRule(t, st, "GET", "/abc", 500, `[]`)

	mustStop(t, srv)
	mustStop(t, srv)

	assertPort(t, srv, 0, false)
	assertReleased(t, port)
	if len(st.ListRequests()) != 1 || len(st.ListRejected()) != 1 || len(st.ListChannels()) != 1 || !st.HasResponseRule("abc", "GET", "/abc") {
		t.Error("stopping the server lost stored data")
	}

	mustStart(t, srv, port)
	if status, _ := call(t, "GET", baseURL(port)+"/abc", ""); status != 500 {
		t.Errorf("got %d after a restart, want 500", status)
	}
}

func TestStopRightAfterStartReleasesThePort(t *testing.T) {
	srv := New(store.New(testCap))
	port := freePort(t)
	for range 50 {
		if err := srv.Start(port); err != nil {
			t.Fatal(err)
		}
		mustStop(t, srv)
	}
	assertReleased(t, port)
}

func TestStopCutsOffASlowCall(t *testing.T) {
	st := store.New(testCap)
	srv := New(st)
	port := freePort(t)
	mustStart(t, srv, port)
	conn := openPartialCall(t, port)

	begin := time.Now()
	mustStop(t, srv)
	if elapsed := time.Since(begin); elapsed < stopGracePeriod || elapsed > stopGracePeriod+3*time.Second {
		t.Errorf("Stop took %s, want about %s", elapsed, stopGracePeriod)
	}

	assertReleased(t, port)
	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(conn); os.IsTimeout(err) {
		t.Error("the slow call was not cut off")
	}
	if got := len(st.ListRequests()); got != 0 {
		t.Errorf("got %d requests from an incomplete call, want 0", got)
	}
}

func TestStopLetsACallInProgressFinish(t *testing.T) {
	st := store.New(testCap)
	srv := New(st)
	port := freePort(t)
	mustStart(t, srv, port)
	conn := openPartialCall(t, port)

	stopped := make(chan error, 1)
	go func() { stopped <- srv.Stop() }()
	for _, running := srv.Port(); running; _, running = srv.Port() {
		time.Sleep(time.Millisecond)
	}
	fmt.Fprint(conn, "cd")

	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("the call in progress was cut off: %v", err)
	}
	resp.Body.Close()
	if err := <-stopped; err != nil {
		t.Error(err)
	}
	if got := st.ListRequests(); len(got) != 1 || string(got[0].Body) != "abcd" {
		t.Errorf("the call in progress was not recorded: %v", got)
	}
}

func TestServerWritesNothingToTheTerminal(t *testing.T) {
	output, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	stdout, stderr, logOutput := os.Stdout, os.Stderr, log.Writer()
	os.Stdout, os.Stderr = output, output
	log.SetOutput(output)
	defer func() {
		os.Stdout, os.Stderr = stdout, stderr
		log.SetOutput(logOutput)
	}()

	st := store.New(testCap)
	srv := New(st)
	capture := srv.handler
	srv.handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panic" {
			panic("net/http logs this")
		}
		capture.ServeHTTP(w, r)
	})
	port := freePort(t)
	mustStart(t, srv, port)
	setRule(t, st, "GET", "/abc", 204, `{}`)
	call(t, "GET", baseURL(port)+"/abc", "")
	call(t, "GET", baseURL(port)+"/_/x", "")
	if resp, err := http.Get(baseURL(port) + "/panic"); err == nil {
		resp.Body.Close()
		t.Error("the panicking call got a response")
	}
	mustStop(t, srv)

	written, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 0 {
		t.Errorf("the server wrote %q", written)
	}
}
