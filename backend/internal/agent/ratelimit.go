package agent

import (
	"context"
	"sync"
	"time"
)

type ctxKey string

const clientIPContextKey ctxKey = "takarin_client_ip"

// WithClientIP attaches the caller IP to ctx so per-IP Gemini quotas can be enforced.
func WithClientIP(ctx context.Context, ip string) context.Context {
	return context.WithValue(ctx, clientIPContextKey, ip)
}

func clientIPFromContext(ctx context.Context) string {
	if ctx == nil {
		return "global"
	}
	if ip, ok := ctx.Value(clientIPContextKey).(string); ok && ip != "" {
		return ip
	}
	return "global"
}

type RateLimitStats struct {
	GlobalRPM   int `json:"global_rpm_limit"`
	GlobalRPD   int `json:"global_rpd_limit"`
	UsedMinute  int `json:"used_last_minute"`
	UsedToday   int `json:"used_today"`
	PerIPRPM    int `json:"per_ip_rpm_limit"`
}

// RateLimiter enforces global RPM/RPD and per-IP RPM caps for Gemini calls.
type RateLimiter struct {
	mu           sync.Mutex
	globalRPM    int
	globalRPD    int
	perIPRPM     int
	globalMinute []time.Time
	ipMinute     map[string][]time.Time
	dayKey       string
	dayCount     int
	now          func() time.Time
}

func NewRateLimiter(globalRPM, globalRPD, perIPRPM int) *RateLimiter {
	if globalRPM <= 0 {
		globalRPM = 10
	}
	if globalRPD <= 0 {
		globalRPD = 200
	}
	if perIPRPM <= 0 {
		perIPRPM = 5
	}
	now := time.Now
	return &RateLimiter{
		globalRPM: globalRPM,
		globalRPD: globalRPD,
		perIPRPM:  perIPRPM,
		ipMinute:  make(map[string][]time.Time),
		dayKey:    now().UTC().Format("2006-01-02"),
		now:       now,
	}
}

// Allow consumes one quota slot for ip or returns false when any cap is reached.
func (rl *RateLimiter) Allow(ip string) bool {
	if rl == nil {
		return true
	}
	if ip == "" {
		ip = "global"
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	cutoff := now.Add(-time.Minute)
	today := now.UTC().Format("2006-01-02")
	if today != rl.dayKey {
		rl.dayKey = today
		rl.dayCount = 0
	}
	if rl.dayCount >= rl.globalRPD {
		return false
	}

	rl.globalMinute = pruneBefore(rl.globalMinute, cutoff)
	if len(rl.globalMinute) >= rl.globalRPM {
		return false
	}

	ipHist := pruneBefore(rl.ipMinute[ip], cutoff)
	if len(ipHist) >= rl.perIPRPM {
		rl.ipMinute[ip] = ipHist
		return false
	}

	// Evict stale IP keys opportunistically to keep memory bounded.
	if len(rl.ipMinute) > 512 {
		for k, times := range rl.ipMinute {
			if len(pruneBefore(times, cutoff)) == 0 {
				delete(rl.ipMinute, k)
			}
		}
	}

	rl.globalMinute = append(rl.globalMinute, now)
	rl.ipMinute[ip] = append(ipHist, now)
	rl.dayCount++
	return true
}

func (rl *RateLimiter) Stats() RateLimitStats {
	if rl == nil {
		return RateLimitStats{}
	}
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := rl.now()
	cutoff := now.Add(-time.Minute)
	if today := now.UTC().Format("2006-01-02"); today != rl.dayKey {
		rl.dayKey = today
		rl.dayCount = 0
	}
	rl.globalMinute = pruneBefore(rl.globalMinute, cutoff)
	return RateLimitStats{
		GlobalRPM:  rl.globalRPM,
		GlobalRPD:  rl.globalRPD,
		UsedMinute: len(rl.globalMinute),
		UsedToday:  rl.dayCount,
		PerIPRPM:   rl.perIPRPM,
	}
}

func pruneBefore(items []time.Time, cutoff time.Time) []time.Time {
	idx := 0
	for idx < len(items) && items[idx].Before(cutoff) {
		idx++
	}
	if idx == 0 {
		return items
	}
	if idx >= len(items) {
		return nil
	}
	return append([]time.Time(nil), items[idx:]...)
}
