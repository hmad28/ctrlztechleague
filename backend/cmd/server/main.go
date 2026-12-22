package main

import (
	"context"
	"log"

	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/db"
	"github.com/hmad28/ctrlztechleague/backend/internal/httpapi"
	"github.com/hmad28/ctrlztechleague/backend/internal/storage"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load() // .env opsional; env asli (hosting) tetap menang
	cfg := config.Load()
	ctx := context.Background()

	var pool *pgxpool.Pool
	if cfg.DatabaseURL == "" {
		log.Println("DATABASE_URL kosong: server jalan tanpa database")
	} else {
		var err error
		pool, err = db.Connect(ctx, cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("database: %v", err)
		}
		defer pool.Close()
	}

	ag := agent.NewService(ctx, cfg.GeminiAPIKey, cfg.GeminiModel)
	if ag.HasLLM() {
		log.Printf("Gemini agent aktif (model: %s)", cfg.GeminiModel)
	} else {
		log.Println("GEMINI_API_KEY kosong: agent berjalan dalam mode fallback deterministik")
	}

	r2 := storage.NewR2Client(storage.R2Config{
		AccountID:       cfg.R2AccountID,
		Bucket:          cfg.R2Bucket,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		PublicBaseURL:   cfg.R2PublicURL,
	})
	if r2.Enabled() {
		log.Printf("Cloudflare R2 aktif (bucket: %s)", r2.Bucket())
	} else {
		log.Println("Cloudflare R2 belum dikonfigurasi: endpoint upload dalam mode nonaktif")
	}

	app := httpapi.NewWithOptions(httpapi.Options{
		Pool:                pool,
		AllowOrigins:        cfg.FrontendOrigins,
		AppBaseURL:          cfg.AppBaseURL,
		Agent:               ag,
		Storage:             r2,
		WhatsAppVerifyToken: cfg.WhatsAppVerifyToken,
		WhatsAppAppSecret:   cfg.WhatsAppAppSecret,
	})
	log.Fatal(app.Listen(":" + cfg.Port))
}
