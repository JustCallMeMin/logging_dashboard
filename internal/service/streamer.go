package service

import (
	"context"
	"logging_dashboard/internal/models"
	"logging_dashboard/internal/repo"
	"sync"
	"time"
)

type Streamer struct {
	repo      repo.LogRepo
	clients   map[*Client]bool
	broadcast chan *models.LogEntryResponse
	register  chan *Client
	unregister chan *Client
	mu        sync.RWMutex
	filter    StreamFilter
}

type Client struct {
	conn     Connection
	send     chan *models.LogEntryResponse
	filter   StreamFilter
	service  string
	level    string
}

type Connection interface {
	WriteJSON(v interface{}) error
	Close() error
}

type StreamFilter struct {
	Service string
	Level   string
}

func NewStreamer(repo repo.LogRepo) *Streamer {
	return &Streamer{
		repo:      repo,
		clients:   make(map[*Client]bool),
		broadcast: make(chan *models.LogEntryResponse, 256),
		register:  make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (s *Streamer) Run(ctx context.Context) {
	for {
		select {
		case client := <-s.register:
			s.mu.Lock()
			s.clients[client] = true
			s.mu.Unlock()

		case client := <-s.unregister:
			s.mu.Lock()
			if _, ok := s.clients[client]; ok {
				delete(s.clients, client)
				close(client.send)
			}
			s.mu.Unlock()

		case entry := <-s.broadcast:
			s.mu.RLock()
			for client := range s.clients {
				if s.shouldSendToClient(client, entry) {
					select {
					case client.send <- entry:
					default:
						close(client.send)
						delete(s.clients, client)
					}
				}
			}
			s.mu.RUnlock()

		case <-ctx.Done():
			return
		}
	}
}

func (s *Streamer) Broadcast(entry *models.LogEntryResponse) {
	select {
	case s.broadcast <- entry:
	default:
	}
}

func (s *Streamer) RegisterClient(conn Connection, filter StreamFilter) *Client {
	client := &Client{
		conn:   conn,
		send:   make(chan *models.LogEntryResponse, 256),
		filter: filter,
		service: filter.Service,
		level:   filter.Level,
	}

	go client.writePump()
	s.register <- client
	return client
}

func (s *Streamer) UnregisterClient(client *Client) {
	s.unregister <- client
}

func (s *Streamer) shouldSendToClient(client *Client, entry *models.LogEntryResponse) bool {
	if client.service != "" && entry.Service != client.service {
		return false
	}
	if client.level != "" && entry.Level != client.level {
		return false
	}
	return true
}

func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case entry, ok := <-c.send:
			if err := c.conn.WriteJSON(entry); err != nil {
				return
			}
			if !ok {
				return
			}

		case <-ticker.C:
			if err := c.conn.WriteJSON(map[string]string{"type": "ping"}); err != nil {
				return
			}
		}
	}
}

