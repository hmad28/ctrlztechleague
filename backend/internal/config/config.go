package config

import (
	"os"
	"strings"
)

type Config struct {
	Port               string
	DatabaseURL        string   // kosong = mode demo in-memory (health: db "disabled")
	FrontendOrigins    []string // origin CORS, dipisah koma
	FrontendPublicURL  string   // base URL untuk link /approve/:token
	GeminiAPIKey       string
	GeminiModel        string
	GoogleCalendarKey  string // optional OAuth access token untuk Google Calendar API v3
	GoogleCalendarID   string // default "primary"
	WAVerifyToken      string // opsional: verifikasi webhook Meta WA Cloud API
	WAAppSecret        string // opsional: HMAC X-Hub-Signature-256
}

func Load() Config {
	origins := splitCSV(getenv("FRONTEND_ORIGIN", "http://localhost:5173"))
	publicURL := getenv("FRONTEND_PUBLIC_URL", origins[0])
	return Config{
		Port:              getenv("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		FrontendOrigins:   origins,
		FrontendPublicURL: strings.TrimRight(publicURL, "/"),
		GeminiAPIKey:      os.Getenv("GEMINI_API_KEY"),
		GeminiModel:       getenv("GEMINI_MODEL", "gemini-2.5-flash"),
		GoogleCalendarKey: os.Getenv("GOOGLE_CALENDAR_ACCESS_TOKEN"),
		GoogleCalendarID:  getenv("GOOGLE_CALENDAR_ID", "primary"),
		WAVerifyToken:     os.Getenv("WA_WEBHOOK_VERIFY_TOKEN"),
		WAAppSecret:       os.Getenv("WA_APP_SECRET"),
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
	if len(out) == 0 {
		return []string{"http://localhost:5173"}
	}
	return out
}
