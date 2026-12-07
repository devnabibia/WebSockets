package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/gorilla/websocket"
)

const (
	writeWait            = 10 * time.Second
	pongWait              = 60 * time.Second
	pingPeriod            = (pongWait * 9) / 10
	maxMessageSize        = 4 * 1024
	sendBufferSize        = 64
	maxHistory            = 50
	maxMessagesPerWindow  = 8
	messageWindow         = 5 * time.Second
)

type event struct {
	Type      string    `json:"type"`
	ID        uint64    `json:"id,omitempty"`
	ClientID  uint64    `json:"clientId,omitempty"`
	Name      string    `json:"name,omitempty"`
	Text      string    `json:"text,omitempty"`
	Timestamp time.Time `json:"timestamp,omitempty"`
	Online    int       `json:"online,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type client struct {
	hub  *hub
	conn *websocket.Conn
	send chan []byte
	id   uint64
	name string
}

type hub struct {
	mu         sync.RWMutex
	clients    map[*client]struct{}
	register   chan *client
	unregister chan *client
	broadcast  chan event
	done       chan struct{}
	history    []event
	nextID     atomic.Uint64
}

func newHub() *hub {
	return &hub{
		clients:    make(map[*client]struct{}),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan event, 256),
		done:       make(chan struct{}),
		history:    make([]event, 0, maxHistory),
	}
}

func (h *hub) sendToAll(payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		select {
		case c.send <- payload:
		default:
			// A slow consumer must not block every other connection.
			go func(slow *client) {
				select {
				case h.unregister <- slow:
				case <-h.done:
				case <-time.After(time.Second):
					_ = slow.conn.Close()
				}
			}(c)
		}
	}
}

func (h *hub) broadcastPresence() {
	h.mu.RLock()
	online := len(h.clients)
	h.mu.RUnlock()
	payload, _ := json.Marshal(event{Type: "presence", Online: online})
	h.sendToAll(payload)
}

func (h *hub) run(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			close(h.done)
			h.mu.Lock()
			for c := range h.clients {
				delete(h.clients, c)
				close(c.send)
				_ = c.conn.Close()
			}
			h.mu.Unlock()
			return
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = struct{}{}
			history := append([]event(nil), h.history...)
			online := len(h.clients)
			h.mu.Unlock()
			for _, item := range history {
				payload, _ := json.Marshal(item)
				select {
				case c.send <- payload:
				default:
					break
				}
			}
			welcome, _ := json.Marshal(event{Type: "welcome", ClientID: c.id, Online: online})
			select {
			case c.send <- welcome:
			default:
			}
			h.broadcastPresence()
		case c := <-h.unregister:
			h.mu.Lock()
			_, exists := h.clients[c]
			if exists {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()
			if exists {
				h.broadcastPresence()
			}
		case item := <-h.broadcast:
			h.mu.Lock()
			h.history = append(h.history, item)
			if len(h.history) > maxHistory {
				h.history = append([]event(nil), h.history[len(h.history)-maxHistory:]...)
			}
			h.mu.Unlock()
			payload, err := json.Marshal(item)
			if err == nil {
				h.sendToAll(payload)
			}
		}
	}
}

func allowedOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true // Non-browser clients commonly omit Origin.
	}
	if strings.EqualFold(origin, "http://"+r.Host) || strings.EqualFold(origin, "https://"+r.Host) {
		return true
	}
	for _, allowed := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if strings.EqualFold(strings.TrimSpace(allowed), origin) {
			return true
		}
	}
	return false
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     allowedOrigin,
}

func cleanName(value string) string {
	value = strings.Join(strings.Fields(value), " ")
	value = strings.TrimSpace(value)
	if len(value) > 24 {
		value = value[:24]
		for !utf8.ValidString(value) {
			value = value[:len(value)-1]
		}
	}
	if value == "" {
		return "Guest"
	}
	return value
}

func (c *client) readPump() {
	defer func() {
		select {
		case c.hub.unregister <- c:
		case <-c.hub.done:
		case <-time.After(time.Second):
			_ = c.conn.Close()
		}
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	windowStart := time.Now()
	messageCount := 0
	for {
		messageType, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		if messageType != websocket.TextMessage {
			continue
		}
		text := strings.TrimSpace(string(raw))
		if text == "" || !utf8.ValidString(text) || len(text) > maxMessageSize {
			continue
		}
		now := time.Now()
		if now.Sub(windowStart) >= messageWindow {
			windowStart = now
			messageCount = 0
		}
		messageCount++
		if messageCount > maxMessagesPerWindow {
			return
		}
		select {
		case c.hub.broadcast <- event{
			Type: "message", ID: c.hub.nextID.Add(1), ClientID: c.id,
			Name: c.name, Text: text, Timestamp: now.UTC(),
		}:
		default:
			return
		}
	}
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()
	for {
		select {
		case payload, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func (h *hub) serveWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("websocket upgrade failed: %v", err)
		return
	}
	c := &client{
		hub: h, conn: conn, send: make(chan []byte, sendBufferSize),
		id: h.nextID.Add(1), name: cleanName(r.URL.Query().Get("name")),
	}
	select {
	case h.register <- c:
	case <-h.done:
		_ = conn.Close()
		return
	case <-r.Context().Done():
		_ = conn.Close()
		return
	}
	go c.writePump()
	c.readPump()
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"service":"websocket-chat","status":"ok"}`))
}

func newServer(h *hub) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	mux.HandleFunc("/ws", h.serveWS)
	mux.Handle("/", http.FileServer(http.Dir("web")))
	addr := os.Getenv("PORT")
	if addr == "" {
		addr = "8080"
	}
	return &http.Server{
		Addr:              ":" + addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	h := newHub()
	go h.run(ctx)
	server := newServer(h)

	go func() {
		log.Printf("WebSocket chat listening on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server failed: %v", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
