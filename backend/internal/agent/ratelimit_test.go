package agent

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiterGlobalAndPerIP(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(4, 6, 2)
	rl.now = func() time.Time { return now }

	if !rl.Allow("1.1.1.1") || !rl.Allow("1.1.1.1") {
		t.Fatal("first two calls for 1.1.1.1 should pass")
	}
	if rl.Allow("1.1.1.1") {
		t.Fatal("third call within minute for 1.1.1.1 should be blocked by per-IP cap")
	}

	if !rl.Allow("2.2.2.2") || !rl.Allow("2.2.2.2") {
		t.Fatal("first two calls for 2.2.2.2 should pass")
	}
	if rl.Allow("3.3.3.3") {
		t.Fatal("fifth call within minute should be blocked by global RPM cap")
	}

	now = now.Add(61 * time.Second)
	if !rl.Allow("3.3.3.3") || !rl.Allow("4.4.4.4") {
		t.Fatal("calls after 1 minute should pass within remaining RPD")
	}
	if rl.Allow("5.5.5.5") {
		t.Fatal("seventh call of the day should be blocked by global RPD cap")
	}

	now = now.Add(24 * time.Hour)
	if !rl.Allow("5.5.5.5") {
		t.Fatal("calls on the next UTC day should reset RPD counter")
	}
}

func TestServiceFallsBackWhenRateLimited(t *testing.T) {
	svc := NewServiceWithLimits("fake-key-for-limit-test", "gemini-3.5-flash-lite", 1, 10, 1)
	_ = svc.limiter.Allow("9.9.9.9")

	ctx := WithClientIP(context.Background(), "9.9.9.9")
	res := svc.ExtractScope(ctx, "Deal Rp3.000.000 untuk 1 video company profile 60 detik, maks 2x revisi", 3000000, "Video Editing")
	if res.Source != "deterministic" {
		t.Fatalf("expected deterministic fallback when Gemini quota is exhausted, got %q", res.Source)
	}
}
