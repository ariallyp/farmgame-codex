package main

import (
	"context"
	"log"
	"os"
	"time"

	"farmgame/internal/config"
	platformmigrate "farmgame/internal/platform/migrate"
	platformmysql "farmgame/internal/platform/mysql"
)

func main() {
	configPath := getenv("FARMGAME_CONFIG", "configs/app.yaml")
	migrationDir := getenv("FARMGAME_MIGRATIONS", "migrations")

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := platformmysql.Open(cfg.MySQL)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := platformmigrate.Up(ctx, db, migrationDir); err != nil {
		log.Fatalf("migrate up: %v", err)
	}
	log.Println("migration completed")
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
