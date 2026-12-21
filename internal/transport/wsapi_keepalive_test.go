package transport

// wsapi_keepalive_test.go — pins the idle-window behaviour the WS server had
// hard-coded: a configurable read deadline, a ping period that always fits
// inside it, and a close frame so a client sees a reason instead of 1006.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"obrt/internal/obs"
)

func TestKeepAliveIntervalFollowsReadTimeout(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want time.Duration
	}{
		{0, 30 * time.Second},                            // unset keeps the historical cadence
		{-1, 30 * time.Second},                           // disabled window still pings
		{90 * time.Second, 30 * time.Second},             // ceiling
		{60 * time.Second, 20 * time.Second},             // a third of the window
		{3 * time.Second, time.Second},                   // a third, no rounding
		{300 * time.Millisecond, 100 * time.Millisecond}, // a third of a short window
		{30 * time.Millisecond, 10 * time.Millisecond},   // floor keeps a ticker sane
	}
	for _, c := range cases {
		if got := keepAliveInterval(c.in); got != c.want {
			t.Fatalf("keepAliveInterval(%s)=%s want %s", c.in, got, c.want)
		}
	}
}

// dialWS starts a server with the given window and returns a client connection.
func dialWS(t *testing.T, readTimeout time.Duration) (*WSServer, *websocket.Conn) {
	t.Helper()
	eng := newEngine()
	port := freePort(t)
	srv := NewWS(WSConfig{
		Host: "127.0.0.1", Port: port, Path: "/", Role: "Api",
		ReadTimeout: readTimeout,
	}, eng, obs.New(obs.Debug, 100, nil))
	if err := srv.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	waitListening(t, port)
	conn, _, err := websocket.DefaultDialer.Dial(fmt.Sprintf("ws://127.0.0.1:%d/", port), http.Header{})
	if err != nil {
		srv.Stop(context.Background())
		t.Fatalf("dial: %v", err)
	}
	return srv, conn
}

// TestWSServerShortReadTimeoutStaysUpWhenClientPongs is the regression guard for
// the original bug: with a window shorter than the old fixed 30s ping, the
// connection must still be alive after several windows, because the ticker now
// follows the window and the pong refreshes the deadline.
func TestWSServerShortReadTimeoutStaysUpWhenClientPongs(t *testing.T) {
	srv, conn := dialWS(t, 600*time.Millisecond)
	defer srv.Stop(context.Background())
	defer conn.Close()

	frames := make(chan map[string]any, 32)
	go func() {
		defer close(frames)
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				frames <- m
			}
		}
	}()

	// Three windows of silence. Without a ping inside the window the server
	// would have dropped the socket here.
	time.Sleep(1800 * time.Millisecond)

	if err := conn.WriteJSON(map[string]any{"action": "get_login_info", "echo": "alive"}); err != nil {
		t.Fatalf("write after idle window: %v", err)
	}
	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("no reply after idle window: connection was dropped")
		case m, ok := <-frames:
			if !ok {
				t.Fatal("connection closed during the idle window")
			}
			if m["retcode"] == nil {
				continue // lifecycle frame
			}
			if m["echo"] != "alive" || m["retcode"].(float64) != 0 {
				t.Fatalf("reply: %+v", m)
			}
			return
		}
	}
}

// TestWSServerReadTimeoutSendsCloseFrame covers the diagnostic half of the
// issue: a peer that never answers pings must be told why, not left with 1006.
func TestWSServerReadTimeoutSendsCloseFrame(t *testing.T) {
	srv, conn := dialWS(t, 400*time.Millisecond)
	defer srv.Stop(context.Background())
	defer conn.Close()

	// gorilla answers pings only from its read loop, and the handler below
	// suppresses even that, so this client stays silent like a stalled peer.
	conn.SetPingHandler(func(string) error { return nil })
	time.Sleep(900 * time.Millisecond)

	_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		_, _, err := conn.ReadMessage()
		if err == nil {
			continue // buffered lifecycle frame
		}
		var ce *websocket.CloseError
		if !errors.As(err, &ce) {
			t.Fatalf("expected a close frame, got %v", err)
		}
		if ce.Code != websocket.CloseGoingAway {
			t.Fatalf("close code=%d text=%q", ce.Code, ce.Text)
		}
		if !strings.Contains(ce.Text, "read timeout") {
			t.Fatalf("close text should name the timeout, got %q", ce.Text)
		}
		return
	}
}

// TestWSServerNegativeReadTimeoutDisablesDeadline documents the opt-out: a
// negative window means the socket is never closed for silence.
func TestWSServerNegativeReadTimeoutDisablesDeadline(t *testing.T) {
	srv, conn := dialWS(t, -1)
	defer srv.Stop(context.Background())
	defer conn.Close()

	frames := make(chan map[string]any, 32)
	go func() {
		defer close(frames)
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var m map[string]any
			if json.Unmarshal(raw, &m) == nil {
				frames <- m
			}
		}
	}()

	time.Sleep(1500 * time.Millisecond)
	if err := conn.WriteJSON(map[string]any{"action": "get_login_info", "echo": "nofuse"}); err != nil {
		t.Fatalf("write: %v", err)
	}
	deadline := time.After(3 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("no reply: disabled deadline still closed the socket")
		case m, ok := <-frames:
			if !ok {
				t.Fatal("connection closed with the deadline disabled")
			}
			if m["retcode"] == nil {
				continue
			}
			if m["echo"] != "nofuse" {
				t.Fatalf("reply: %+v", m)
			}
			return
		}
	}
}
