package httpapi

import (
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3"
)

type ipBurstLimiter struct {
	mu      sync.Mutex
	maxReq  int
	window  time.Duration
	buckets map[string][]time.Time
	now     func() time.Time
}

func newIPBurstLimiter(maxPerMin int) *ipBurstLimiter {
	if maxPerMin <= 0 {
		maxPerMin = 30
	}
	return &ipBurstLimiter{
		maxReq:  maxPerMin,
		window:  time.Minute,
		buckets: make(map[string][]time.Time),
		now:     time.Now,
	}
}

func (l *ipBurstLimiter) allow(ip string) (bool, int) {
	if ip == "" {
		ip = "unknown"
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	cutoff := now.Add(-l.window)

	hist := l.buckets[ip]
	idx := 0
	for idx < len(hist) && hist[idx].Before(cutoff) {
		idx++
	}
	if idx > 0 {
		hist = append([]time.Time(nil), hist[idx:]...)
	}

	if len(hist) >= l.maxReq {
		l.buckets[ip] = hist
		retrySec := int(hist[0].Add(l.window).Sub(now).Seconds()) + 1
		if retrySec < 1 {
			retrySec = 1
		}
		return false, retrySec
	}

	if len(l.buckets) > 1024 {
		for k, times := range l.buckets {
			if len(times) == 0 || times[len(times)-1].Before(cutoff) {
				delete(l.buckets, k)
			}
		}
	}

	l.buckets[ip] = append(hist, now)
	return true, 0
}

func (l *ipBurstLimiter) middleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		ok, retryAfter := l.allow(c.IP())
		if !ok {
			c.Set("Retry-After", strconv.Itoa(retryAfter))
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error":               "Terlalu banyak permintaan ke Agen AI, silakan coba lagi sebentar.",
				"retry_after_seconds": retryAfter,
			})
		}
		return c.Next()
	}
}
