package hub

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

const defaultAccountID = "local"

// Event represents an event payload sent over SSE to the web UI.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Hub manages active SSE browser connections and broadcasts events scoped per account.
type Hub struct {
	mu      sync.RWMutex
	clients map[chan string]string // client channel -> accountID
}

// New creates a new SSE Hub.
func New() *Hub {
	h := &Hub{
		clients: make(map[chan string]string),
	}

	// Keepalive heartbeat every 20 seconds to all connected clients
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			h.broadcastAll("ping", map[string]int64{"time": time.Now().Unix()})
		}
	}()

	return h
}

func formatSSE(eventType string, data any) (string, error) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, string(jsonData)), nil
}

func (h *Hub) broadcastAll(eventType string, data any) {
	msg, err := formatSSE(eventType, data)
	if err != nil {
		log.Printf("[hub] failed to marshal event data: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

// BroadcastTo sends an event only to SSE clients belonging to accountID.
func (h *Hub) BroadcastTo(accountID, eventType string, data any) {
	if accountID == "" {
		accountID = defaultAccountID
	}
	msg, err := formatSSE(eventType, data)
	if err != nil {
		log.Printf("[hub] failed to marshal event data: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch, owner := range h.clients {
		if owner != accountID {
			continue
		}
		select {
		case ch <- msg:
		default:
			// client channel full, drop to prevent blocking
		}
	}
}

// Broadcast sends an event to clients on the default local workspace.
func (h *Hub) Broadcast(eventType string, data any) {
	h.BroadcastTo(defaultAccountID, eventType, data)
}

// ServeAccount handles an SSE connection scoped to a specific accountID.
func (h *Hub) ServeAccount(w http.ResponseWriter, r *http.Request, accountID string) {
	if accountID == "" {
		accountID = defaultAccountID
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	msgChan := make(chan string, 64)

	h.mu.Lock()
	h.clients[msgChan] = accountID
	h.mu.Unlock()

	defer func() {
		h.mu.Lock()
		delete(h.clients, msgChan)
		close(msgChan)
		h.mu.Unlock()
	}()

	// Send initial connected event
	fmt.Fprintf(w, "event: connected\ndata: {\"status\":\"ok\"}\n\n")
	flusher.Flush()

	notify := r.Context().Done()
	for {
		select {
		case <-notify:
			return
		case msg := <-msgChan:
			fmt.Fprint(w, msg)
			flusher.Flush()
		}
	}
}

// ServeHTTP handles incoming SSE client requests for the default local workspace.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.ServeAccount(w, r, defaultAccountID)
}
