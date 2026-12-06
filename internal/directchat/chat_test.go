package directchat

import (
	"context"
	"testing"
)

func TestSlowSubscriberDoesNotBlockAnotherSubscriber(t *testing.T) {
	c := &chat{subscribers: make(map[*subscription]struct{})}
	slowCtx, stopSlow := context.WithCancel(t.Context())
	defer stopSlow()
	fastCtx, stopFast := context.WithCancel(t.Context())
	defer stopFast()
	slow := &subscription{messages: make(chan message, queueSize), cancel: stopSlow}
	fast := &subscription{messages: make(chan message, queueSize), cancel: stopFast}
	if !c.subscribe(slow) || !c.subscribe(fast) {
		t.Fatal("expected both subscriptions to be admitted")
	}

	for id := 1; id <= queueSize+1; id++ {
		msg, ok := c.commit("alice", "hello")
		if !ok || msg.ID != id {
			t.Fatalf("commit %d = %+v (%v)", id, msg, ok)
		}
		select {
		case got := <-fast.messages:
			if got != msg {
				t.Fatalf("fast subscriber received %+v, want %+v", got, msg)
			}
		default:
			t.Fatalf("fast subscriber did not receive commit %d", id)
		}
	}
	if slowCtx.Err() == nil || fastCtx.Err() != nil {
		t.Fatalf("only slow subscriber should be canceled: slow = %v, fast = %v", slowCtx.Err(), fastCtx.Err())
	}
}
