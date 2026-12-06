package directchat

import (
	"context"
	"sync"
)

const (
	maxMessages    = 1000
	maxSubscribers = 16
	queueSize      = 16
)

type message struct {
	ID             int    `json:"id"`
	ConversationID string `json:"conversation_id"`
	Sender         string `json:"sender"`
	Text           string `json:"text"`
}

type subscription struct {
	messages chan message
	cancel   context.CancelFunc
}

// chat owns this conversation's committed records and live subscriptions.
// The mutex makes commit and fan-out one ordered step without doing network I/O.
type chat struct {
	mu          sync.Mutex
	messages    []message
	subscribers map[*subscription]struct{}
}

func (c *chat) commit(sender, text string) (message, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.messages) >= maxMessages {
		return message{}, false
	}
	msg := message{
		ID:             len(c.messages) + 1,
		ConversationID: conversationID,
		Sender:         sender,
		Text:           text,
	}
	c.messages = append(c.messages, msg)
	for sub := range c.subscribers {
		select {
		case sub.messages <- msg:
		default:
			// A slow connection loses its subscription, not the committed record.
			delete(c.subscribers, sub)
			sub.cancel()
		}
	}
	return msg, true
}

func (c *chat) subscribe(sub *subscription) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.subscribers) >= maxSubscribers {
		return false
	}
	c.subscribers[sub] = struct{}{}
	return true
}

func (c *chat) unsubscribe(sub *subscription) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// The handler exits on context cancellation; no queue needs to be closed.
	delete(c.subscribers, sub)
}
