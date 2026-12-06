// Package directchat serves the loopback-only direct chat demo.
package directchat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

const (
	conversationID = "alice-bob"
	maxTextBytes   = 4096
	maxBodyBytes   = 28 << 10 // Also fits a 4096-byte string encoded as JSON escapes.
	writeTimeout   = 3 * time.Second
)

// NewHandler creates a fresh in-memory conversation with fixed demo identities.
func NewHandler() http.Handler {
	demo := &chat{subscribers: make(map[*subscription]struct{})}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /conversations/"+conversationID+"/messages", forParticipant(demo.post))
	mux.HandleFunc("GET /conversations/"+conversationID+"/events", forParticipant(demo.events))
	return mux
}

func forParticipant(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
		var user string
		if strings.EqualFold(scheme, "Bearer") {
			switch token {
			case "demo-alice":
				user = "alice"
			case "demo-bob":
				user = "bob"
			case "demo-carol":
				user = "carol"
			}
		}
		if user == "" {
			w.Header().Set("WWW-Authenticate", `Bearer realm="go-im-demo"`)
			http.Error(w, "demo authentication required", http.StatusUnauthorized)
			return
		}
		if user != "alice" && user != "bob" {
			http.Error(w, "not a conversation participant", http.StatusForbidden)
			return
		}
		next(w, r, user)
	}
}

func (c *chat) post(w http.ResponseWriter, r *http.Request, sender string) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	var input struct {
		Text string `json:"text"`
	}
	err = decoder.Decode(&input)
	if err == nil {
		// Require exactly one JSON value, not a valid prefix followed by more input.
		if err = decoder.Decode(new(json.RawMessage)); err == nil {
			err = errors.New("unexpected second JSON value")
		} else if err == io.EOF {
			err = nil
		}
	}
	text := strings.TrimSpace(input.Text)
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
		return
	case err != nil || text == "" || len(text) > maxTextBytes:
		http.Error(w, "expected a non-empty text of at most 4096 bytes", http.StatusBadRequest)
		return
	}

	msg, ok := c.commit(sender, text)
	if !ok {
		http.Error(w, "demo message store is full", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// A lost response does not undo the commit; idempotency is a later slice.
	_ = json.NewEncoder(w).Encode(msg)
}

func (c *chat) events(w http.ResponseWriter, r *http.Request, _ string) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	sub := &subscription{messages: make(chan message, queueSize), cancel: cancel}
	// Reserve the subscription before sending 101 so a subsequent POST can see it.
	if !c.subscribe(sub) {
		http.Error(w, "demo connection limit reached", http.StatusServiceUnavailable)
		return
	}
	defer c.unsubscribe(sub)

	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept writes its own error response.
	}
	defer conn.CloseNow()
	// CloseRead drains control frames and cancels the returned context on disconnect.
	ctx = conn.CloseRead(ctx)
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case msg := <-sub.messages:
			if err := writeMessage(ctx, conn, msg); err != nil {
				return
			}
		}
	}
}

func writeMessage(ctx context.Context, conn *websocket.Conn, msg message) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return wsjson.Write(ctx, conn, msg)
}
