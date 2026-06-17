package db

import (
	"context"
	"locator/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
)

func (c *Client) UpsertPlanes(ctx context.Context, planes []models.Plane) error {
	now := time.Now().UTC()
	batch := pgx.Batch{}
	for _, plane := range planes {
		batch.Queue(`
		INSERT INTO planes_live (icao24, callsign, lat, lon, alt, speed, heading, country, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (icao24) DO UPDATE SET
		callsign = EXCLUDED.callsign,
		lat = EXCLUDED.lat,
		lon = EXCLUDED.lon,
		alt = EXCLUDED.alt,
		speed = EXCLUDED.speed,
		heading = EXCLUDED.heading,
		country = EXCLUDED.country,
		recorded_at = EXCLUDED.recorded_at`,
			plane.Icao24, plane.Callsign, plane.Lat, plane.Lon, plane.Alt, plane.Speed, plane.Heading, plane.Country, now)
	}
	return c.Pool.SendBatch(ctx, &batch).Close()
}

func (c *Client) InsertHistory(ctx context.Context, planes []models.Plane) error {
	now := time.Now().UTC()
	batch := pgx.Batch{}
	for _, plane := range planes {
		batch.Queue(`
		INSERT INTO planes_history (icao24, callsign, lat, lon, alt, speed, heading, country, recorded_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) `,
			plane.Icao24, plane.Callsign, plane.Lat, plane.Lon, plane.Alt, plane.Speed, plane.Heading, plane.Country, now)
	}
	return c.Pool.SendBatch(ctx, &batch).Close()
}
