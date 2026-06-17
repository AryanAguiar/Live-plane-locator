package db

import "context"

func (c *Client) Migrate(ctx context.Context) error {
	_, err := c.Pool.Exec(ctx, `
	CREATE TABLE IF NOT EXISTS planes_live (
		icao24 VARCHAR(255) PRIMARY KEY,
		callsign VARCHAR(255),
		lat FLOAT,
		lon FLOAT,
		alt FLOAT,
		speed FLOAT,
		heading FLOAT,
		country VARCHAR(255),
		recorded_at TIMESTAMP
	)`)
	if err != nil {
		return err
	}

	_, err = c.Pool.Exec(ctx, `
	CREATE TABLE IF NOT EXISTS planes_history (
		id SERIAL PRIMARY KEY,
		icao24 VARCHAR(255),
		callsign VARCHAR(255),
		lat FLOAT,
		lon FLOAT,
		alt FLOAT,
		speed FLOAT,
		heading FLOAT,
		country VARCHAR(255),
		recorded_at TIMESTAMP
	)`)
	if err != nil {
		return err
	}

	return nil
}
