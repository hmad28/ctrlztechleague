package config

import (
	"os"
	"strings"
)

type Config struct {
	Port                string
	DatabaseURL         string   // kosong = jalan tanpa DB (health: db "disabled")
	FrontendOrigins     []string // origin yang boleh akses API (CORS), dipisah koma
	AppBaseURL          string   // URL publik frontend untuk tautan /approve/:token
	GeminiAPIKey        string
	GeminiModel         string
	WhatsAppVerifyToken string // opsional: verifikasi webhook Meta Cloud API
	WhatsAppAppSecret   string // opsional: verifikasi X-Hub-Signature-256
	R2AccountID         string
	R2Bucket            string
	R2AccessKeyID       string
	R2SecretAccessKey   string
	R2PublicURL         string
}

func Load() Config {
	return Config{
		Port:                getenv("PORT", "8080"),
		DatabaseURL:         os.Getenv("DATABASE_URL"),
		FrontendOrigins:     splitCSV(getenv("FRONTEND_ORIGIN", "http://localhost:5173")),
		AppBaseURL:          strings.TrimRight(getenv("APP_BASE_URL", "http://localhost:5173"), "/"),
		GeminiAPIKey:        os.Getenv("GEMINI_API_KEY"),
		GeminiModel:         getenv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		WhatsAppVerifyToken: os.Getenv("WHATSAPP_VERIFY_TOKEN"),
		WhatsAppAppSecret:   os.Getenv("WHATSAPP_APP_SECRET"),
		R2AccountID:         os.Getenv("R2_ACCOUNT_ID"),
		R2Bucket:            getenv("R2_BUCKET", "takarin-assets"),
		R2AccessKeyID:       os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey:   os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2PublicURL:         strings.TrimRight(getenv("R2_PUBLIC_URL", "https://takarin-assets.reycannavaro.dev"), "/"),
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
