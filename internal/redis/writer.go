package redis

import (
	"context"
	"encoding/json"
	"locator/internal/models"

	// "locator/internal/ws"
	"time"
)

const (
	planeTTL      = 60 * time.Second
	updateChannel = "planes:updates"
)

func (c *Client) SetPlane(ctx context.Context, plane models.Plane) error {
	key := "plane:" + plane.Icao24
	data, err := json.Marshal(plane)
	if err != nil {
		return err
	}
	return c.Client.Set(ctx, key, data, planeTTL).Err()
}

func (c *Client) PublishPlane(ctx context.Context, plane models.Plane) error {
	data, err := json.Marshal(plane)
	if err != nil {
		return err
	}
	return c.Client.Publish(ctx, updateChannel, data).Err()
}

// func (c *Client) SubscribePlanes(ctx context.Context, hub *ws.Hub) {
// 	pubsub := c.Client.Subscribe(ctx, updateChannel)
// 	defer pubsub.Close()

// 	ch := pubsub.Channel()

// 	for {
// 		select {
// 		case msg := <-ch:
// 			hub.Broadcast([]byte(msg.Payload))
// 		case <-ctx.Done():
// 			return
// 		}
// 	}
// }

func (c *Client) SubscribePlanes(ctx context.Context) <-chan []byte {
	pubsub := c.Client.Subscribe(ctx, updateChannel)
	ch := make(chan []byte, 100)

	go func() {
		defer pubsub.Close()
		defer close(ch)

		for msg := range pubsub.Channel() {
			select {
			case ch <- []byte(msg.Payload):
			case <-ctx.Done():
				return
			}
		}
	}()

	return ch
}
