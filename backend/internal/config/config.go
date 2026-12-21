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
