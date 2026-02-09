// Package sse provides Server-Sent Events functionality for real-time updates.
package sse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

// Client represents an SSE client connection.
type Client struct {
	ID       string
	Channels map[string]bool
	Writer   http.ResponseWriter
	Done     chan bool
	mu       sync.RWMutex
}

// Broker manages SSE connections and message broadcasting.
type Broker struct {
	clients    map[string]*Client
	channels   map[string]map[string]*Client // channel -> clientID -> client
	mu         sync.RWMutex
	logger     *zap.Logger
	heartbeat  time.Duration
}

// NewBroker creates a new SSE broker.
func NewBroker(logger *zap.Logger) *Broker {
	return &Broker{
		clients:   make(map[string]*Client),
		channels:  make(map[string]map[string]*Client),
		logger:    logger,
		heartbeat: 30 * time.Second,
	}
}

// Message represents an SSE message.
type Message struct {
	Channel   string      `json:"channel"`
	Event     string      `json:"event"`
	Data      interface{} `json:"data"`
	Timestamp time.Time   `json:"timestamp"`
	ID        string      `json:"id"`
}

// Start begins the broker's heartbeat and cleanup routines.
func (b *Broker) Start() {
	go b.heartbeatLoop()
}

// heartbeatLoop sends periodic pings to keep connections alive.
func (b *Broker) heartbeatLoop() {
	ticker := time.NewTicker(b.heartbeat)
	defer ticker.Stop()

	for range ticker.C {
		b.mu.RLock()
		clients := make([]*Client, 0, len(b.clients))
		for _, client := range b.clients {
			clients = append(clients, client)
		}
		b.mu.RUnlock()

		for _, client := range clients {
			select {
			case <-client.Done:
				b.RemoveClient(client.ID)
			default:
				b.sendPing(client)
			}
		}
	}
}

// sendPing sends a ping comment to keep the connection alive.
func (b *Broker) sendPing(client *Client) {
	client.mu.RLock()
	defer client.mu.RUnlock()

	flusher, ok := client.Writer.(http.Flusher)
	if !ok {
		return
	}

	fmt.Fprintf(client.Writer, ":ping\n\n")
	flusher.Flush()
}

// AddClient adds a new client to the broker.
func (b *Broker) AddClient(w http.ResponseWriter, clientID string, channels []string) *Client {
	b.mu.Lock()
	defer b.mu.Unlock()

	client := &Client{
		ID:       clientID,
		Channels: make(map[string]bool),
		Writer:   w,
		Done:     make(chan bool),
	}

	for _, ch := range channels {
		client.Channels[ch] = true

		if b.channels[ch] == nil {
			b.channels[ch] = make(map[string]*Client)
		}
		b.channels[ch][clientID] = client
	}

	b.clients[clientID] = client
	b.logger.Info("sse client connected", zap.String("client_id", clientID), zap.Strings("channels", channels))

	return client
}

// RemoveClient removes a client from the broker.
func (b *Broker) RemoveClient(clientID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	client, exists := b.clients[clientID]
	if !exists {
		return
	}

	// Remove from channels
	for ch := range client.Channels {
		if channelClients, ok := b.channels[ch]; ok {
			delete(channelClients, clientID)
			if len(channelClients) == 0 {
				delete(b.channels, ch)
			}
		}
	}

	close(client.Done)
	delete(b.clients, clientID)
	b.logger.Info("sse client disconnected", zap.String("client_id", clientID))
}

// Broadcast sends a message to all clients subscribed to a channel.
func (b *Broker) Broadcast(channel string, event string, data interface{}) {
	b.mu.RLock()
	channelClients, exists := b.channels[channel]
	if !exists || len(channelClients) == 0 {
		b.mu.RUnlock()
		return
	}

	// Copy clients to avoid holding lock during send
	clients := make([]*Client, 0, len(channelClients))
	for _, client := range channelClients {
		clients = append(clients, client)
	}
	b.mu.RUnlock()

	message := Message{
		Channel:   channel,
		Event:     event,
		Data:      data,
		Timestamp: time.Now(),
		ID:        generateMessageID(),
	}

	for _, client := range clients {
		select {
		case <-client.Done:
			b.RemoveClient(client.ID)
		default:
			b.sendMessage(client, message)
		}
	}
}

// sendMessage sends a message to a specific client.
func (b *Broker) sendMessage(client *Client, msg Message) {
	client.mu.RLock()
	defer client.mu.RUnlock()

	flusher, ok := client.Writer.(http.Flusher)
	if !ok {
		return
	}

	data, err := json.Marshal(msg)
	if err != nil {
		b.logger.Error("failed to marshal sse message", zap.Error(err))
		return
	}

	// SSE format: event: <event>\ndata: <data>\nid: <id>\n\n
	fmt.Fprintf(client.Writer, "event: %s\n", msg.Channel)
	fmt.Fprintf(client.Writer, "id: %s\n", msg.ID)
	fmt.Fprintf(client.Writer, "data: %s\n\n", data)
	flusher.Flush()
}

// generateMessageID creates a unique message ID.
func generateMessageID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// GetChannelStats returns statistics about connected clients per channel.
func (b *Broker) GetChannelStats() map[string]int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	stats := make(map[string]int)
	for channel, clients := range b.channels {
		stats[channel] = len(clients)
	}
	return stats
}

// ActiveConnections returns the number of active SSE connections.
func (b *Broker) ActiveConnections() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.clients)
}
