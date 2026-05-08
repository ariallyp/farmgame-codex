package main

import (
	"log"
	"os"

	"farmgame/internal/config"
	platformmysql "farmgame/internal/platform/mysql"
	platformredis "farmgame/internal/platform/redis"
	"farmgame/internal/server"
)

func main() {
	configPath := getenv("FARMGAME_CONFIG", "configs/app.yaml")
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := platformmysql.Open(cfg.MySQL)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	redis, err := platformredis.Open(cfg.Redis)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer redis.Close()

	router := server.NewRouter(cfg, db, redis)
	log.Printf("farmgame server listening on %s", cfg.App.HTTPAddr)
	if err := router.Run(cfg.App.HTTPAddr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
