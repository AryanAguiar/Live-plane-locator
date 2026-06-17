package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	conn     *websocket.Conn
	send     chan []byte
	viewport Viewport
	hub      *Hub
	mu       sync.RWMutex
}

type Viewport struct {
	MinLat float64 `json:"minLat"`
	MinLon float64 `json:"minLon"`
	MaxLat float64 `json:"maxLat"`
	MaxLon float64 `json:"maxLon"`
}

func (c *Client) InViewport(lat, lon float64) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return lat >= c.viewport.MinLat &&
		lat <= c.viewport.MaxLat &&
		lon >= c.viewport.MinLon &&
		lon <= c.viewport.MaxLon
}
