package ws

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/liliksetyawan/kasir/internal/adapter/auth"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// Origin check happens at the CORS middleware layer; permissive here
	// so the WS upgrade isn't blocked when the CORS layer already passed
	// the request through.
	CheckOrigin: func(*http.Request) bool { return true },
}

// Handler returns an http.HandlerFunc that upgrades to WS. The query
// param ?topic=terminal:T-01 (or ?topic=manager) chooses subscription;
// the token is provided as ?token=... since browsers can't set
// Authorization headers on WS connects.
func (h *Hub) Handler(verifier *auth.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, "missing token", http.StatusUnauthorized)
			return
		}
		claims, err := verifier.Verify(r.Context(), token)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		topic := strings.TrimSpace(r.URL.Query().Get("topic"))
		if topic == "" {
			topic = TopicManager
		}
		if topic == TopicManager && !claims.HasRole("manager") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		c := &client{
			id:    claims.Subject + ":" + uuid.NewString()[:8],
			topic: topic,
			send:  make(chan []byte, 32),
		}
		h.register(c)

		// reader: discards client → server messages (we only push) but
		// uses the read loop to detect disconnect.
		go func() {
			defer func() {
				h.unregister(c)
				_ = conn.Close()
			}()
			conn.SetReadLimit(512)
			_ = conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			conn.SetPongHandler(func(string) error {
				return conn.SetReadDeadline(time.Now().Add(60 * time.Second))
			})
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					return
				}
			}
		}()

		// writer: drains c.send + periodic ping.
		go func() {
			ticker := time.NewTicker(keepaliveInterval)
			defer ticker.Stop()
			for {
				select {
				case msg, ok := <-c.send:
					if !ok {
						_ = conn.WriteMessage(websocket.CloseMessage, []byte{})
						return
					}
					_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
					if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
						return
					}
				case <-ticker.C:
					_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
					if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
						return
					}
				}
			}
		}()

		// Greet the client with a hello message so the React side can
		// confirm "subscribed" without waiting for the first event.
		hello, _ := json.Marshal(Envelope{Type: "hello", Data: json.RawMessage(`{"topic":"` + topic + `"}`)})
		select {
		case c.send <- hello:
		default:
		}
	}
}
