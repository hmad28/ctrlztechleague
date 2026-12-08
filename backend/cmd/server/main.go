package main

import (
	"context"
	"log"

	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/db"
	"github.com/hmad28/ctrlztechleague/backend/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // .env opsional; env asli (hosting) tetap menang
	cfg := config.Load()

	var pool *pgxpool.Pool
	if cfg.DatabaseURL == "" {
		log.Println("DATABASE_URL kosong: server jalan tanpa database")
	} else {
		var err error
		pool, err = db.Connect(context.Background(), cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer pool.Close()
	}

	app := httpapi.New(pool, cfg.FrontendOrigins)
	log.Fatal(app.Listen(":" + cfg.Port))
}
