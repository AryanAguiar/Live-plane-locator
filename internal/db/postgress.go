package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Client struct {
	Pool *pgxpool.Pool
}

func NewClient(connString string) (*Client, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Client{Pool: pool}, nil
}

func (c *Client) CleanUpHistory(ctx context.Context, duration time.Duration) error {
	cutoff := time.Now().Add(-duration)
	_, err := c.Pool.Exec(ctx, `DELETE FROM planes_history WHERE recorded_at < $1`, cutoff)
	return err
}
