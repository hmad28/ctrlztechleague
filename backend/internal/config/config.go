package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port              string
	DatabaseURL       string // Empty falls back to in-memory demo store.
	FrontendOrigins   []string
	FrontendPublicURL string
	GeminiAPIKey      string
	GeminiModel       string
	GeminiRPM         int
	GeminiRPD         int
	AIHTTPRPM         int
	GoogleCalendarKey string
	GoogleCalendarID  string
	WAVerifyToken     string
	WAAppSecret       string
	R2AccountID       string
	R2Bucket          string
	R2AccessKeyID     string
	R2SecretAccessKey string
	R2PublicURL       string
}

func Load() Config {
	origins := splitCSV(getenv("FRONTEND_ORIGIN", "http://localhost:5173"))
	publicURL := firstNonEmpty(os.Getenv("FRONTEND_PUBLIC_URL"), os.Getenv("APP_BASE_URL"), origins[0])
	return Config{
		Port:              getenv("PORT", "8080"),
		DatabaseURL:       os.Getenv("DATABASE_URL"),
		FrontendOrigins:   origins,
		FrontendPublicURL: strings.TrimRight(publicURL, "/"),
		GeminiAPIKey:      os.Getenv("GEMINI_API_KEY"),
		GeminiModel:       getenv("GEMINI_MODEL", "gemini-3.5-flash-lite"),
		GeminiRPM:         getenvInt("GEMINI_RPM_LIMIT", 10),
		GeminiRPD:         getenvInt("GEMINI_RPD_LIMIT", 200),
		AIHTTPRPM:         getenvInt("AI_HTTP_RPM_LIMIT", 30),
		GoogleCalendarKey: os.Getenv("GOOGLE_CALENDAR_ACCESS_TOKEN"),
		GoogleCalendarID:  getenv("GOOGLE_CALENDAR_ID", "primary"),
		WAVerifyToken:     os.Getenv("WA_WEBHOOK_VERIFY_TOKEN"),
		WAAppSecret:       os.Getenv("WA_APP_SECRET"),
		R2AccountID:       os.Getenv("R2_ACCOUNT_ID"),
		R2Bucket:          getenv("R2_BUCKET", "takarin-assets"),
		R2AccessKeyID:     os.Getenv("R2_ACCESS_KEY_ID"),
		R2SecretAccessKey: os.Getenv("R2_SECRET_ACCESS_KEY"),
		R2PublicURL:       os.Getenv("R2_PUBLIC_URL"),
	}
}

func getenvInt(key string, fallback int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		return fallback
	}
	return v
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			return trimmed
		}
	}
	return ""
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
