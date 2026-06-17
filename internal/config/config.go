package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	RedisAddr       string
	PostgresAddr    string
	OpenSkyURL      string
	OpenSkyUsername string
	OpenSkyPassword string
	PollInterval    int
	OpenSkyMinLat   string
	OpenSkyMaxLat   string
	OpenSkyMinLon   string
	OpenSkyMaxLon   string
}

func LoadConfig() *Config {
	pollIntervalStr := os.Getenv("POLL_INTERVAL")
	PostgresAddr := os.Getenv("DATABASE_URL")
	RedisAddr := os.Getenv("REDIS_ADDR")
	OpenSkyURL := os.Getenv("OPENSKY_URL")
	OpenSkyUsername := os.Getenv("OPENSKY_CLIENT_ID")
	OpenSkyPassword := os.Getenv("OPENSKY_CLIENT_SECRET")
	OpenSkyMinLat := os.Getenv("OPENSKY_LAMIN")
	OpenSkyMaxLat := os.Getenv("OPENSKY_LAMAX")
	OpenSkyMinLon := os.Getenv("OPENSKY_LOMIN")
	OpenSkyMaxLon := os.Getenv("OPENSKY_LOMAX")
	pollInterval, err := strconv.Atoi(pollIntervalStr)
	if err != nil {
		pollInterval = 10
	}

	if PostgresAddr == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	if RedisAddr == "" {
		log.Fatal("REDIS_ADDR is not set")
	}

	if OpenSkyURL == "" {
		log.Fatal("OPENSKY_URL is not set")
	}

	if OpenSkyUsername == "" {
		log.Fatal("OPENSKY_CLIENT_ID is not set")
	}

	if OpenSkyPassword == "" {
		log.Fatal("OPENSKY_CLIENT_SECRET is not set")
	}

	if OpenSkyMinLat == "" {
		log.Fatal("OPENSKY_LAMIN is not set")
	}

	if OpenSkyMaxLat == "" {
		log.Fatal("OPENSKY_LAMAX is not set")
	}

	if OpenSkyMinLon == "" {
		log.Fatal("OPENSKY_LOMIN is not set")
	}

	if OpenSkyMaxLon == "" {
		log.Fatal("OPENSKY_LOMAX is not set")
	}

	return &Config{
		RedisAddr:       RedisAddr,
		PostgresAddr:    PostgresAddr,
		OpenSkyURL:      OpenSkyURL,
		OpenSkyUsername: OpenSkyUsername,
		OpenSkyPassword: OpenSkyPassword,
		PollInterval:    pollInterval,
		OpenSkyMinLat:   OpenSkyMinLat,
		OpenSkyMaxLat:   OpenSkyMaxLat,
		OpenSkyMinLon:   OpenSkyMinLon,
		OpenSkyMaxLon:   OpenSkyMaxLon,
	}
}
