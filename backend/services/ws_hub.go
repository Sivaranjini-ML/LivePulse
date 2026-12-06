package services

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"livepulse/backend/models"

	"github.com/gorilla/websocket"
)

const (
	wsWriteWait      = 10 * time.Second
	wsPongWait       = 60 * time.Second
	wsPingPeriod     = (wsPongWait * 9) / 10
	wsMaxMessageSize = 512
)

// WSClient represents a single connected WebSocket viewer for a specific poll.
type WSClient struct {
	hub    *WSHub
	pollID string
	conn   *websocket.Conn
	send   chan []byte
}

// wsSubscription pairs a client with a poll ID.
type wsSubscription struct {
	pollID string
	client *WSClient
}

// wsBroadcast carries a serialized PollResults payload for a poll room.
type wsBroadcast struct {
	pollID string
	data   []byte
}

// WSHub manages active WebSocket connections grouped by poll ID and fans out
// real-time updates received from Redis Pub/Sub.
type WSHub struct {
	mu         sync.RWMutex
	rooms      map[string]map[*WSClient]bool
	register   chan wsSubscription
	unregister chan wsSubscription
	broadcast  chan wsBroadcast
	redisSvc   *RedisService
}

// NewWSHub creates a new WSHub backed by RedisService.
func NewWSHub(redisSvc *RedisService) *WSHub {
	return &WSHub{
		rooms:      make(map[string]map[*WSClient]bool),
		register:   make(chan wsSubscription, 64),
		unregister: make(chan wsSubscription, 64),
		broadcast:  make(chan wsBroadcast, 256),
		redisSvc:   redisSvc,
	}
}

// Run starts the hub's event loop and Redis Pub/Sub listener until ctx is cancelled.
func (h *WSHub) Run(ctx context.Context) {
	go h.listenRedisUpdates(ctx)

	for {
		select {
		case <-ctx.Done():
			h.closeAll()
			return
		case sub := <-h.register:
			h.mu.Lock()
			if h.rooms[sub.pollID] == nil {
				h.rooms[sub.pollID] = make(map[*WSClient]bool)
			}
			h.rooms[sub.pollID][sub.client] = true
			h.mu.Unlock()
		case sub := <-h.unregister:
			h.removeClient(sub.pollID, sub.client)
		case msg := <-h.broadcast:
			h.mu.RLock()
			clients := h.rooms[msg.pollID]
			for client := range clients {
				select {
				case client.send <- msg.data:
				default:
					// Slow or dead client; drop outside RLock via unregister channel.
					select {
					case h.unregister <- wsSubscription{pollID: msg.pollID, client: client}:
					default:
					}
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *WSHub) removeClient(pollID string, client *WSClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	clients, ok := h.rooms[pollID]
	if !ok {
		return
	}
	if _, exists := clients[client]; exists {
		delete(clients, client)
		close(client.send)
		if len(clients) == 0 {
			delete(h.rooms, pollID)
		}
	}
}

func (h *WSHub) closeAll() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for pollID, clients := range h.rooms {
		for client := range clients {
			close(client.send)
			_ = client.conn.Close()
		}
		delete(h.rooms, pollID)
	}
}

// listenRedisUpdates subscribes to Redis Pub/Sub and forwards poll updates to room clients.
func (h *WSHub) listenRedisUpdates(ctx context.Context) {
	for {
		if ctx.Err() != nil {
			return
		}

		pubsub := h.redisSvc.SubscribePollUpdates(ctx)
		ch := pubsub.Channel()

		for {
			select {
			case <-ctx.Done():
				_ = pubsub.Close()
				return
			case msg, ok := <-ch:
				if !ok {
					_ = pubsub.Close()
					goto reconnect
				}
				var results models.PollResults
				if err := json.Unmarshal([]byte(msg.Payload), &results); err != nil {
					log.Printf("ws_hub: invalid redis message: %v", err)
					continue
				}
				h.broadcast <- wsBroadcast{
					pollID: results.PollID,
					data:   []byte(msg.Payload),
				}
			}
		}

	reconnect:
		log.Println("ws_hub: Redis Pub/Sub channel closed, reconnecting in 2s...")
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}

// RegisterClient registers a WebSocket connection for a poll, sends initial results,
// and starts read/write pumps.
func (h *WSHub) RegisterClient(pollID string, conn *websocket.Conn, initialResults *models.PollResults) {
	client := &WSClient{
		hub:    h,
		pollID: pollID,
		conn:   conn,
		send:   make(chan []byte, 64),
	}

	h.register <- wsSubscription{pollID: pollID, client: client}

	if initialResults != nil {
		if payload, err := json.Marshal(initialResults); err == nil {
			client.send <- payload
		}
	}

	go client.writePump()
	go client.readPump()
}

// ActiveConnections returns the number of active WebSocket clients for a poll.
func (h *WSHub) ActiveConnections(pollID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.rooms[pollID])
}

func (c *WSClient) readPump() {
	defer func() {
		c.hub.unregister <- wsSubscription{pollID: c.pollID, client: c}
		_ = c.conn.Close()
	}()

	c.conn.SetReadLimit(wsMaxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(wsPongWait))
	})

	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			break
		}
	}
}

func (c *WSClient) writePump() {
	ticker := time.NewTicker(wsPingPeriod)
	defer func() {
		ticker.Stop()
		_ = c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
