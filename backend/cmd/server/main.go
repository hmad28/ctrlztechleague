package main

import (
	"context"
	"log"

	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/db"
	"github.com/hmad28/ctrlztechleague/backend/internal/httpapi"
	"github.com/hmad28/ctrlztechleague/backend/internal/storage"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // Optional locally; hosting env vars take precedence.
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

	agentSvc := agent.NewServiceWithLimits(cfg.GeminiAPIKey, cfg.GeminiModel, cfg.GeminiRPM, cfg.GeminiRPD, 5)
	if agentSvc.HasGemini() {
		log.Printf("Gemini Agent aktif (%s, limit=%d rpm / %d rpd)", cfg.GeminiModel, cfg.GeminiRPM, cfg.GeminiRPD)
	} else {
		log.Println("GEMINI_API_KEY kosong: menggunakan mode agen deterministik untuk demo")
	}

	storageClient := storage.NewR2Client(storage.R2Config{
		AccountID:       cfg.R2AccountID,
		Bucket:          cfg.R2Bucket,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		PublicBaseURL:   cfg.R2PublicURL,
	})
	if storageClient.Enabled() {
		log.Printf("Cloudflare R2 aktif (bucket=%s)", storageClient.Bucket())
	} else {
		log.Println("R2 storage belum dikonfigurasi: endpoint upload media akan mengembalikan 503")
	}

	app := httpapi.NewWithDeps(pool, repo, agentSvc, storageClient, cfg)
	log.Fatal(app.Listen(":" + cfg.Port))
}
