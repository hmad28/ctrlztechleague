package main

import (
	"context"
	"log"

	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/db"
	"github.com/hmad28/ctrlztechleague/backend/internal/httpapi"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // .env opsional; env asli (hosting) tetap menang
	cfg := config.Load()

	var pool *pgxpool.Pool
	var repo store.Repository
	if cfg.DatabaseURL == "" {
		log.Println("DATABASE_URL kosong: menjalankan mode demo in-memory (Takar.in)")
		repo = store.NewMemoryStore()
	} else {
		var err error
		pool, err = db.Connect(context.Background(), cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer pool.Close()

		ps, err := store.NewPostgresStore(context.Background(), pool)
		if err != nil {
			log.Fatalf("postgres store: %v", err)
		}
		repo = ps
		log.Println("PostgreSQL terhubung dan siap")
	}

	agentSvc := agent.NewService(cfg.GeminiAPIKey, cfg.GeminiModel)
	if agentSvc.HasGemini() {
		log.Printf("Gemini Agent aktif (%s)", cfg.GeminiModel)
	} else {
		log.Println("GEMINI_API_KEY kosong: menggunakan mode agen deterministik untuk demo")
	}

	app := httpapi.NewWithDeps(pool, repo, agentSvc, cfg)
	log.Fatal(app.Listen(":" + cfg.Port))
}
