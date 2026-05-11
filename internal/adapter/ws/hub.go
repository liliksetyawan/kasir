// Package ws is the in-process pub/sub that fans out sale events to all
// connected terminals + manager dashboards. Each WS client subscribes to
// a topic ("terminal:<id>" or "manager") on connect; the SalePublisher
// writes one envelope per relevant subscriber. No external broker —
// this is single-instance by design; multi-instance fan-out is a Redis
// pub/sub swap on the Hub interface.
package ws

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"
)

const (
	// TopicManager receives every sale event. Cashier terminals only
	// receive events from their own terminal.
	TopicManager = "manager"
)

// Envelope is the wire format. Type lets the React client switch on it
// without parsing Data.
type Envelope struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// client is one WS connection. Writes go through send (buffered) so a
// slow reader can't block other broadcasts.
type client struct {
	id    string
	topic string
	send  chan []byte
}

// Hub tracks active clients and routes broadcasts.
type Hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	log     *slog.Logger
}

func NewHub(log *slog.Logger) *Hub {
	return &Hub{clients: map[*client]struct{}{}, log: log}
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
	h.log.Info("ws client connected", "id", c.id, "topic", c.topic)
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	if _, ok := h.clients[c]; ok {
		delete(h.clients, c)
		close(c.send)
	}
	h.mu.Unlock()
	h.log.Info("ws client disconnected", "id", c.id, "topic", c.topic)
}

// Broadcast sends env to every client whose topic matches OR whose
// topic is TopicManager (manager dashboards see everything).
func (h *Hub) Broadcast(topic string, env Envelope) {
	payload, err := json.Marshal(env)
	if err != nil {
		h.log.Error("ws marshal", "err", err)
		return
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.topic != topic && c.topic != TopicManager {
			continue
		}
		select {
		case c.send <- payload:
		default:
			// drop on slow client — back-pressure beats blocking the publisher
			h.log.Warn("ws send dropped (slow client)", "id", c.id)
		}
	}
}

// keepaliveInterval keeps NAT/proxy timeouts from killing idle sockets.
const keepaliveInterval = 30 * time.Second
