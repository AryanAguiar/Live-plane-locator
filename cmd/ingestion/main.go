package main

import (
	"context"
	"encoding/json"
	"locator/internal/config"
	"locator/internal/db"
	"locator/internal/fetcher"
	"locator/internal/models"
	"locator/internal/redis"
	"log"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/joho/godotenv"
)

var (
	latestPlanes   []models.Plane
	latestPlanesMu sync.RWMutex
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	cfg := config.LoadConfig()

	dbClient, err := db.NewClient(cfg.PostgresAddr)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer dbClient.Pool.Close()

	if err := dbClient.Migrate(context.Background()); err != nil {
		log.Fatal("Migration failed: ", err)
	}
	log.Println("Database Migration successful")

	redisClient, err := redis.NewClient(cfg.RedisAddr)
	if err != nil {
		log.Fatal("Failed to connect to redis:", err)
	}
	defer redisClient.Client.Close()

	fetcherClient := fetcher.NewClient(cfg.OpenSkyURL, cfg.OpenSkyUsername, cfg.OpenSkyPassword, cfg.OpenSkyMinLat, cfg.OpenSkyMaxLat, cfg.OpenSkyMinLon, cfg.OpenSkyMaxLon)

	process := func(ctx context.Context, fetcherClient *fetcher.Client, dbClient *db.Client, redisClient *redis.Client) error {
		log.Println("Fetching planes...")
		resp, err := fetcherClient.FetchStates(ctx)
		if err != nil {
			return err
		}

		planes := fetcher.ParsePlanes(resp)
		log.Printf("Fetched %d planes", len(planes))

		latestPlanesMu.Lock()
		latestPlanes = planes
		latestPlanesMu.Unlock()

		if err := dbClient.UpsertPlanes(ctx, planes); err != nil {
			log.Println("Batch upsert failed:", err)
		} else {
			log.Printf("Upserted %d planes to DB", len(planes))
		}

		for _, plane := range planes {
			data, err := json.Marshal(plane)
			if err != nil {
				continue
			}
			if err := redisClient.Client.Publish(ctx, "planes:updates", data).Err(); err != nil {
				log.Printf("Failed to publish plane %s: %v", plane.Icao24, err)
				break
			}
		}

		return nil
	}

	// pollTicker := time.NewTicker(time.Duration(cfg.PollInterval) * time.Second)
	// defer pollTicker.Stop()

	pollTicker := time.NewTicker(time.Duration(cfg.PollInterval) * time.Second)
	pollTicker.Stop()
	defer pollTicker.Stop()

	historyTicker := time.NewTicker(10 * time.Minute)
	defer historyTicker.Stop()

	cleanUpTicker := time.NewTicker(1 * time.Hour)
	defer cleanUpTicker.Stop()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	controlCh, err := redisClient.SubscribeControl(ctx)
	if err != nil {
		log.Fatal("Failed to subscribe to control channel:", err)
	}
	// if err := process(ctx, fetcherClient, dbClient, redisClient); err != nil {
	// 	log.Println("Error processing planes:", err)
	// }

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down gracefully...")
			return
		case msg := <-controlCh:
			if msg == "start" {
				log.Println("Client connected, starting polling")
				pollTicker.Reset(time.Duration(cfg.PollInterval) * time.Second)
			} else if msg == "stop" {
				log.Println("Client disconnected, stopping polling")
				pollTicker.Stop()
			}
		case <-pollTicker.C:
			log.Println("Ticker fired")
			if err := process(ctx, fetcherClient, dbClient, redisClient); err != nil {
				log.Println("Error processing planes:", err)
			}
		case <-historyTicker.C:
			latestPlanesMu.RLock()
			snapshot := make([]models.Plane, len(latestPlanes))
			copy(snapshot, latestPlanes)
			latestPlanesMu.RUnlock()
			if err := dbClient.InsertHistory(ctx, snapshot); err != nil {
				log.Println("Error inserting history:", err)
			}
		case <-cleanUpTicker.C:
			log.Println("Running history cleanup...")
			if err := dbClient.CleanUpHistory(ctx, 24*time.Hour); err != nil {
				log.Println("Error cleaning up:", err)
			} else {
				log.Println("History cleanup successful")
			}
		}

	}
}
