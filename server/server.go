// Package server runs the HTTP server that captures inbound calls.
package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"mockapi/store"
)

const (
	minPort = 1
	maxPort = 65535

	stopGracePeriod    = 2 * time.Second
	shadowCheckTimeout = 500 * time.Millisecond
)

// Server captures calls into a store. It can be started, moved to another port
// and stopped repeatedly, and its methods are safe for concurrent use.
type Server struct {
	handler http.Handler

	// lifecycle serializes Start and Stop. Port does not take it, so it never
	// waits for calls in progress to drain.
	lifecycle sync.Mutex
	active    atomic.Pointer[instance]
}

// instance is one http.Server bound to one port.
type instance struct {
	port       int
	httpServer *http.Server
	served     chan struct{} // closed once Serve has returned and released the port
}

// New returns a stopped server that records calls in st.
func New(st *store.Store) *Server {
	return &Server{handler: captureHandler(st)}
}

// Start listens on port on all network interfaces. A server that is already
// running moves to port, or stays where it is if port is unavailable.
func (s *Server) Start(port int) error {
	if port < minPort || port > maxPort {
		return fmt.Errorf("port must be between %d and %d, got %d", minPort, maxPort, port)
	}

	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	previous := s.active.Load()
	if previous != nil && previous.port == port {
		return nil
	}

	listener, err := listenOnAllInterfaces(port)
	if err != nil {
		return fmt.Errorf("cannot listen on port %d: %w", port, err)
	}
	s.serve(listener, port)

	if previous == nil {
		return nil
	}
	if err := previous.stop(); err != nil {
		return fmt.Errorf("now listening on port %d, but closing port %d failed: %w", port, previous.port, err)
	}
	return nil
}

// Stop releases the port. Calls in progress get a short grace period and are
// then cut off. Stopping a stopped server does nothing.
func (s *Server) Stop() error {
	s.lifecycle.Lock()
	defer s.lifecycle.Unlock()

	current := s.active.Swap(nil)
	if current == nil {
		return nil
	}
	if err := current.stop(); err != nil {
		return fmt.Errorf("closing port %d failed: %w", current.port, err)
	}
	return nil
}

// Port returns the port in use, and whether the server is running.
func (s *Server) Port() (port int, running bool) {
	current := s.active.Load()
	if current == nil {
		return 0, false
	}
	return current.port, true
}

func (s *Server) serve(listener net.Listener, port int) {
	started := &instance{
		port: port,
		httpServer: &http.Server{
			Handler: s.handler,
			// Without this, net/http answers "OPTIONS *" itself and the call is
			// never recorded.
			DisableGeneralOptionsHandler: true,
			ErrorLog:                     log.New(io.Discard, "", 0),
		},
		served: make(chan struct{}),
	}
	s.active.Store(started)

	go func() {
		defer close(started.served)
		_ = started.httpServer.Serve(listener)
		// Serve can also end on its own if the listener fails. Port must then
		// report the server as stopped.
		s.active.CompareAndSwap(started, nil)
	}()
}

func (i *instance) stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), stopGracePeriod)
	defer cancel()

	err := i.httpServer.Shutdown(ctx)
	if errors.Is(err, context.DeadlineExceeded) {
		err = i.httpServer.Close()
	}
	// Shutdown can return before Serve has registered the listener, in which
	// case only Serve closes it.
	<-i.served
	return err
}

func listenOnAllInterfaces(port int) (net.Listener, error) {
	if err := checkNotShadowed(port); err != nil {
		return nil, err
	}
	return net.Listen("tcp", ":"+strconv.Itoa(port))
}

// checkNotShadowed returns an error if another program already accepts local
// calls on port. macOS lets a listener on all interfaces share its port with a
// more specific one, such as a development server on localhost. Listening then
// succeeds, but the other program receives the calls.
func checkNotShadowed(port int) error {
	for _, loopback := range []string{"127.0.0.1", "::1"} {
		address := net.JoinHostPort(loopback, strconv.Itoa(port))
		conn, err := net.DialTimeout("tcp", address, shadowCheckTimeout)
		if err != nil {
			continue
		}
		_ = conn.Close()
		return fmt.Errorf("another program is listening on %s: %w", address, syscall.EADDRINUSE)
	}
	return nil
}
