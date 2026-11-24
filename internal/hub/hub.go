package hub

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Event represents an event payload sent over SSE to the web UI.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

// Hub manages active SSE browser connections and broadcasts events.
type Hub struct {
	mu      sync.RWMutex
	clients map[chan string]bool
}

// New creates a new SSE Hub.
func New() *Hub {
	h := &Hub{
		clients: make(map[chan string]bool),
	}

	// Keepalive heartbeat every 20 seconds
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			h.Broadcast("ping", map[string]int64{"time": time.Now().Unix()})
		}
	}()

	return h
}

// Broadcast sends an event to all connected SSE clients.
func (h *Hub) Broadcast(eventType string, data any) {
	jsonData, err := json.Marshal(data)
	if err != nil {
		log.Printf("[hub] failed to marshal event data: %v", err)
		return
	}

	msg := fmt.Sprintf("event: %s\ndata: %s\n\n", eventType, string(jsonData))

	h.mu.RLock()
	defer h.mu.RUnlock()

	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
			// client channel full, drop to prevent blocking
		}
	}
}

// ServeHTTP handles incoming SSE client requests at /events.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	msgChan := make(chan string, 64)

	h.mu.Lock()
	h.clients[msgChan] = true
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
