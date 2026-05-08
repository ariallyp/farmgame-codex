package main

import (
	"fmt"
	"log"
	"os"

	"farmgame/internal/config"
	platformmysql "farmgame/internal/platform/mysql"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: go run ./cmd/devcheck <player_id> [mature_plot <plot_index>]")
	}

	cfg, err := config.Load("configs/app.yaml")
	if err != nil {
		log.Fatal(err)
	}
	db, err := platformmysql.Open(cfg.MySQL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	playerID := os.Args[1]
	if len(os.Args) >= 4 && os.Args[2] == "mature_plot" {
		_, err := db.Exec(`UPDATE farm_plot
SET mature_at = DATE_SUB(NOW(), INTERVAL 1 MINUTE),
    wither_at = DATE_ADD(NOW(), INTERVAL 1 HOUR),
    updated_at = NOW()
WHERE player_id = ? AND plot_index = ?`, playerID, os.Args[3])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("plot matured")
		return
	}
	var fertQuantity int64
	var fertLedgerCount int
	var fertilizerRecordCount int
	var stealRecordCount int
	var stealLedgerCount int
	var dailyStealCount int
	var outboxPending int
	var outboxDone int
	if err := db.Get(&fertQuantity, `SELECT COALESCE(MAX(quantity), 0) FROM player_item WHERE player_id = ? AND item_id = 'fert_quick'`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&fertLedgerCount, `SELECT COUNT(*) FROM item_ledger WHERE player_id = ? AND action = 'fertilize'`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&fertilizerRecordCount, `SELECT COUNT(*) FROM plot_fertilizer_record WHERE player_id = ?`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&stealRecordCount, `SELECT COUNT(*) FROM plot_steal_record WHERE thief_player_id = ?`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&stealLedgerCount, `SELECT COUNT(*) FROM wallet_ledger WHERE player_id = ? AND action = 'steal'`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&dailyStealCount, `SELECT COALESCE(MAX(steal_total_count), 0) FROM player_daily_counter WHERE player_id = ? AND action_date = CURRENT_DATE()`, playerID); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&outboxPending, `SELECT COUNT(*) FROM outbox_event WHERE status = 0`); err != nil {
		log.Fatal(err)
	}
	if err := db.Get(&outboxDone, `SELECT COUNT(*) FROM outbox_event WHERE status = 1`); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("fertQuantity=%d fertLedgerCount=%d fertilizerRecordCount=%d stealRecordCount=%d stealLedgerCount=%d dailyStealCount=%d outboxPending=%d outboxDone=%d\n",
		fertQuantity,
		fertLedgerCount,
		fertilizerRecordCount,
		stealRecordCount,
		stealLedgerCount,
		dailyStealCount,
		outboxPending,
		outboxDone,
	)
}
