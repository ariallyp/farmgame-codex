package main

import (
	"context"
	"log"
	"os"
	"time"

	"farmgame/internal/config"
	"farmgame/internal/outbox"
	platformmysql "farmgame/internal/platform/mysql"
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

	repo := outbox.NewRepository(db)
	workerID := "worker-" + getenv("COMPUTERNAME", "local")
	log.Println("farmgame worker started")
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		if err := pollOutbox(context.Background(), repo, workerID); err != nil {
			log.Printf("poll outbox: %v", err)
		}
		<-ticker.C
	}
}

func pollOutbox(ctx context.Context, repo *outbox.Repository, workerID string) error {
	events, err := repo.ClaimPending(ctx, workerID, 20, time.Now().Add(30*time.Second))
	if err != nil {
		return err
	}
	for _, event := range events {
		log.Printf("consume outbox event id=%d type=%s aggregate=%s", event.EventID, event.EventType, event.AggregateID)
		if err := repo.MarkDone(ctx, event.EventID); err != nil {
			return err
		}
	}
	return nil
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
