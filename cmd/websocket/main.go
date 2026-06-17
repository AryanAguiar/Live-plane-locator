package main

import (
	"context"
	"log"
	"net/http"

	"locator/internal/config"
	"locator/internal/redis"
	"locator/internal/ws"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	cfg := config.LoadConfig()

	redisClient, err := redis.NewClient(cfg.RedisAddr)
	if err != nil {
		log.Fatal("Error creating redis client:", err)
	}
	defer redisClient.Client.Close()

	hub := ws.NewHub()
	go hub.Run()

	planeCh := redisClient.SubscribePlanes(context.Background())
	go func() {
		for plane := range planeCh {
			hub.Broadcast(plane)
		}
	}()

	go func() {
		for {
			select {
			case <-hub.OnStart:
				redisClient.Client.Publish(context.Background(), "locator:control", "start")
			case <-hub.OnStop:
				redisClient.Client.Publish(context.Background(), "locator:control", "stop")
			}
		}
	}()
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		ws.ServeWS(hub, w, r)
	})

	log.Println("Starting websocket server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("ListenAndServe: ", err)
	}
}
