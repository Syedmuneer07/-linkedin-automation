package api

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// SSEEvent is the payload sent to clients
type SSEEvent struct {
	Type      string      `json:"type"`
	Job       interface{} `json:"job,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// Broadcaster manages SSE subscribers
type Broadcaster struct {
	mu      sync.Mutex
	clients map[chan SSEEvent]struct{}
}

func NewBroadcaster() *Broadcaster {
	return &Broadcaster{clients: make(map[chan SSEEvent]struct{})}
}

func (b *Broadcaster) Broadcast(e SSEEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.clients {
		// non-blocking send
		select {
		case ch <- e:
		default:
			// drop if slow
		}
	}
}

// ServeHTTP handles an SSE subscription
func (b *Broadcaster) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// If ADMIN_USER is configured, require a token in query or Authorization header
	if os.Getenv("ADMIN_USER") != "" {
		// accept ?token=... as workaround for EventSource
		token := r.URL.Query().Get("token")
		if token == "" {
			auth := r.Header.Get("Authorization")
			if len(auth) >= 7 && auth[:7] == "Bearer " {
				token = auth[7:]
			}
		}
		if token == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		claims := &Claims{}
		if _, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) { return jwtKey, nil }); err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan SSEEvent, 10)
	b.mu.Lock()
	b.clients[ch] = struct{}{}
	b.mu.Unlock()

	defer func() {
		b.mu.Lock()
		delete(b.clients, ch)
		b.mu.Unlock()
		close(ch)
	}()

	notify := r.Context().Done()
	for {
		select {
		case <-notify:
			return
		case ev := <-ch:
			bs, err := json.Marshal(ev)
			if err != nil {
				log.Printf("failed to marshal event: %v", err)
				continue
			}
			// write SSE event
			_, _ = w.Write([]byte("data: "))
			_, _ = w.Write(bs)
			_, _ = w.Write([]byte("\n\n"))
			flusher.Flush()
		}
	}
}
