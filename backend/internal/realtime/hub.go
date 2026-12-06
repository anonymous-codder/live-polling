package realtime

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Hub holds ONE Redis subscription for every poll and hands each message
// to the browsers that are watching that poll on this server.
type Hub struct {
	rdb     *redis.Client
	mu      sync.RWMutex
	clients map[string]map[chan string]struct{} // pollID -> set of watcher channels
}

func NewHub(rdb *redis.Client) *Hub {
	return &Hub{rdb: rdb, clients: make(map[string]map[chan string]struct{})}
}

// Run listens to Redis until ctx is cancelled. Start it in a goroutine.
func (h *Hub) Run(ctx context.Context) {
	pubsub := h.rdb.PSubscribe(ctx, "poll:*:updates")
	defer pubsub.Close()

	// Wait until Redis confirms the subscription is active.
	if _, err := pubsub.Receive(ctx); err != nil {
		log.Printf("hub: could not subscribe: %v", err)
		return
	}
	log.Println("hub: subscribed to poll updates")

		// Reconnects automatically if Redis drops. When idle, it checks the connection
	// every 30 s (the default is 3 s, which wastes commands on a metered Redis plan).
	messages := pubsub.Channel(redis.WithChannelHealthCheckInterval(30 * time.Second))
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-messages:
			if !ok {
				return
			}
			pollID := strings.TrimSuffix(strings.TrimPrefix(msg.Channel, "poll:"), ":updates")
			h.broadcast(pollID, msg.Payload)
		}
	}
}

// Subscribe registers a watcher for one poll. Call the returned function when done.
func (h *Hub) Subscribe(pollID string) (<-chan string, func()) {
	ch := make(chan string, 16)

	h.mu.Lock()
	if h.clients[pollID] == nil {
		h.clients[pollID] = make(map[chan string]struct{})
	}
	h.clients[pollID][ch] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		delete(h.clients[pollID], ch)
		if len(h.clients[pollID]) == 0 {
			delete(h.clients, pollID)
		}
		h.mu.Unlock()
	}
	return ch, unsubscribe
}

func (h *Hub) broadcast(pollID, payload string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients[pollID] {
		select {
		case ch <- payload:
		default:
			// This watcher is too slow. Skip; the next message has full counts anyway.
		}
	}
}