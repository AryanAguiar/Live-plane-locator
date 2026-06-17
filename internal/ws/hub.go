package ws

import (
	"encoding/json"
	"locator/internal/models"
)

type Hub struct {
	clients    map[*Client]bool
	register   chan *Client
	unregister chan *Client
	broadcast  chan []byte
	HasClients chan bool
	OnStart    chan struct{}
	OnStop     chan struct{}
}

func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan []byte),
		HasClients: make(chan bool),
		OnStart:    make(chan struct{}, 1),
		OnStop:     make(chan struct{}, 1),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			if len(h.clients) == 1 {
				h.OnStart <- struct{}{}
			}
		case client := <-h.unregister:
			delete(h.clients, client)
			close(client.send)
			if len(h.clients) == 0 {
				h.OnStop <- struct{}{}
			}
		case msg := <-h.broadcast:
			var plane models.Plane
			json.Unmarshal(msg, &plane)
			for client := range h.clients {
				if client.InViewport(plane.Lat, plane.Lon) {
					select {
					case client.send <- msg:
					default:
						close(client.send)
						delete(h.clients, client)
					}
				}
			}
		}
	}
}

func (h *Hub) Broadcast(msg []byte) {
	h.broadcast <- msg
}
