package directchat_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jerry-chao/go-im/internal/directchat"
)

const conversation = "/conversations/alice-bob"

type message struct {
	ID             int    `json:"id"`
	ConversationID string `json:"conversation_id"`
	Sender         string `json:"sender"`
	Text           string `json:"text"`
}

func TestOnlineDirectChat(t *testing.T) {
	srv := httptest.NewServer(directchat.NewHandler())
	defer srv.Close()
	testOnline(t, srv.URL)
}

func testOnline(t *testing.T, base string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	bob := connect(t, ctx, base, "demo-bob")
	defer bob.CloseNow()

	// An authenticated outsider must not be able to enqueue a message or subscribe.
	status, _ := submit(t, ctx, base, "demo-carol", `{"text":"not allowed"}`)
	if status != http.StatusForbidden {
		t.Fatalf("Carol send status = %d, want 403", status)
	}
	rejectSubscription(t, ctx, base, "demo-carol", http.StatusForbidden)

	status, ack := submit(t, ctx, base, "demo-alice", `{"text":"hello Bob"}`)
	if status != http.StatusCreated || ack.ID == 0 || ack.Sender != "alice" || ack.ConversationID != "alice-bob" || ack.Text != "hello Bob" {
		t.Fatalf("Alice submit = %d, %+v; want a committed message from Alice", status, ack)
	}
	var received message
	if err := wsjson.Read(ctx, bob, &received); err != nil {
		t.Fatalf("Bob did not receive a message: %v", err)
	}
	if received != ack {
		t.Fatalf("Bob received %+v, Alice committed %+v", received, ack)
	}
}

func TestUnauthenticatedDirectChat(t *testing.T) {
	srv := httptest.NewServer(directchat.NewHandler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	status, _ := submit(t, ctx, srv.URL, "", `{"text":"hello"}`)
	if status != http.StatusUnauthorized {
		t.Fatalf("unauthenticated send = %d, want 401", status)
	}
	rejectSubscription(t, ctx, srv.URL, "", http.StatusUnauthorized)
}

func TestConcurrentCommitsAreDeliveredInOrder(t *testing.T) {
	srv := httptest.NewServer(directchat.NewHandler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	bob := connect(t, ctx, srv.URL, "demo-bob")
	defer bob.CloseNow()

	const count = 8
	committed := make(chan message, count)
	start := make(chan struct{})
	var sends sync.WaitGroup
	for i := range count {
		sends.Go(func() {
			<-start
			body := fmt.Sprintf(`{"text":"message %d"}`, i)
			status, ack, err := post(ctx, srv.URL, "demo-alice", body)
			if err != nil || status != http.StatusCreated {
				t.Errorf("send %d: status %d, error %v", i, status, err)
				return
			}
			committed <- ack
		})
	}
	close(start)
	sends.Wait()
	close(committed)
	byID := make(map[int]message)
	for msg := range committed {
		byID[msg.ID] = msg
	}
	if len(byID) != count {
		t.Fatalf("committed %d distinct messages, want %d", len(byID), count)
	}
	for id := 1; id <= count; id++ {
		var got message
		if err := wsjson.Read(ctx, bob, &got); err != nil || got.ID != id || got != byID[id] {
			t.Fatalf("event %d = %+v (%v); want %+v", id, got, err, byID[id])
		}
	}
}

func TestServerContextCancellationDisconnectsSubscriber(t *testing.T) {
	root, stop := context.WithCancel(t.Context())
	defer stop()
	finished := make(chan struct{})
	demo := directchat.NewHandler()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer close(finished)
		demo.ServeHTTP(w, r)
	}))
	srv.Config.BaseContext = func(net.Listener) context.Context { return root }
	srv.Start()
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	bob := connect(t, ctx, srv.URL, "demo-bob")
	defer bob.CloseNow()

	stop()
	select {
	case <-finished:
	case <-ctx.Done():
		t.Fatal("WebSocket handler did not exit after server context cancellation")
	}
	if _, _, err := bob.Read(ctx); err == nil || ctx.Err() != nil {
		t.Fatalf("connection should close before the client deadline; read error = %v", err)
	}
}

func TestOfflineCommitDoesNotReplayOnNewConnection(t *testing.T) {
	srv := httptest.NewServer(directchat.NewHandler())
	defer srv.Close()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	status, offline := submit(t, ctx, srv.URL, "demo-alice", `{"text":"before Bob connects"}`)
	if status != http.StatusCreated || offline.ID == 0 {
		t.Fatalf("offline submit = %d, %+v", status, offline)
	}
	bob := connect(t, ctx, srv.URL, "demo-bob")
	defer bob.CloseNow()
	status, next := submit(t, ctx, srv.URL, "demo-alice", `{"text":"after Bob connects"}`)
	if status != http.StatusCreated || next.ID == 0 || next.ID == offline.ID {
		t.Fatalf("second submit = %d, %+v (first %+v)", status, next, offline)
	}
	var received message
	if err := wsjson.Read(ctx, bob, &received); err != nil || received != next {
		t.Fatalf("Bob received %+v (%v), want only %+v", received, err, next)
	}
}

func TestInvalidMessageIsRejected(t *testing.T) {
	srv := httptest.NewServer(directchat.NewHandler())
	defer srv.Close()
	for _, tc := range []struct {
		name string
		body string
		want int
	}{
		{"blank", `{"text":"  "}`, http.StatusBadRequest},
		{"client cannot choose sender", `{"text":"hello","sender":"bob"}`, http.StatusBadRequest},
		{"second JSON value", `{"text":"hello"}{}`, http.StatusBadRequest},
		{"text too long", `{"text":"` + strings.Repeat("a", 4097) + `"}`, http.StatusBadRequest},
		{"body too large", `{"text":"` + strings.Repeat("a", 30<<10) + `"}`, http.StatusRequestEntityTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			if status, _ := submit(t, ctx, srv.URL, "demo-alice", tc.body); status != tc.want {
				t.Fatalf("status = %d, want %d", status, tc.want)
			}
		})
	}
}

func dial(ctx context.Context, base, token string) (*websocket.Conn, *http.Response, error) {
	opts := &websocket.DialOptions{HTTPHeader: make(http.Header)}
	if token != "" {
		opts.HTTPHeader.Set("Authorization", "Bearer "+token)
	}
	return websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+conversation+"/events", opts)
}

func connect(t *testing.T, ctx context.Context, base, token string) *websocket.Conn {
	t.Helper()
	conn, _, err := dial(ctx, base, token)
	if err != nil {
		t.Fatalf("connect WebSocket: %v", err)
	}
	return conn
}

func rejectSubscription(t *testing.T, ctx context.Context, base, token string, want int) {
	t.Helper()
	conn, resp, err := dial(ctx, base, token)
	if conn != nil {
		conn.CloseNow()
	}
	if err == nil || resp == nil || resp.StatusCode != want {
		t.Fatalf("subscription = %v (%v), want HTTP %d rejection", resp, err, want)
	}
}

func submit(t *testing.T, ctx context.Context, base, token, body string) (int, message) {
	t.Helper()
	status, ack, err := post(ctx, base, token, body)
	if err != nil {
		t.Fatal(err)
	}
	return status, ack
}

func post(ctx context.Context, base, token, body string) (int, message, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+conversation+"/messages", bytes.NewBufferString(body))
	if err != nil {
		return 0, message{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, message{}, err
	}
	defer resp.Body.Close()
	var ack message
	if resp.StatusCode == http.StatusCreated {
		err = json.NewDecoder(resp.Body).Decode(&ack)
	} else {
		_, err = io.Copy(io.Discard, resp.Body)
	}
	return resp.StatusCode, ack, err
}
