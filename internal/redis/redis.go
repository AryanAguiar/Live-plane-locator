package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	Client *redis.Client
}

func NewClient(addr string) (*Client, error) {
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{Client: client}, nil
}

func (c *Client) SubscribeControl(ctx context.Context) (<-chan string, error) {
	pubsub := c.Client.Subscribe(ctx, "locator:control")
	ch := make(chan string)

	go func() {
		defer pubsub.Close()
		for msg := range pubsub.Channel() {
			ch <- msg.Payload
		}
	}()

	return ch, nil
}
