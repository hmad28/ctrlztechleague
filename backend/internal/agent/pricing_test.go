package agent

import (
	"context"
	"testing"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

func TestCalculateFeeDeterministic(t *testing.T) {
	rules := models.RateRules{
		MinorPct:     10,
		ModeratePct:  20,
		MajorPct:     40,
		MinorFlat:    150000,
		ModerateFlat: 350000,
		MajorFlat:    750000,
		HourlyRate:   150000,
	}

	fee, _ := CalculateFee(3000000, models.PricingComplexityPercent, rules, 0, models.TierModerate, 4)
	if fee != 600000 {
		t.Fatalf("complexity_percent moderate = %d, want 600000", fee)
	}

	feeFlat, _ := CalculateFee(3000000, models.PricingComplexityFlat, rules, 0, models.TierMajor, 4)
	if feeFlat != 750000 {
		t.Fatalf("complexity_flat major = %d, want 750000", feeFlat)
	}

	feeEffort, _ := CalculateFee(3000000, models.PricingEffortRate, rules, 0, models.TierMinor, 3)
	if feeEffort != 450000 {
		t.Fatalf("effort_rate 3h = %d, want 450000", feeEffort)
	}
}

func TestSuggestDeadlineSkipsBusySlots(t *testing.T) {
	init := "2026-12-22"
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	slots := []models.BusySlot{
		{Date: "2026-12-23", Label: "Full Day Shoot", HoursBusy: 8},
	}

	got, delay, collided := SuggestDeadline(&init, 4, slots, now)
	if got != "2026-12-24" {
		t.Fatalf("suggested deadline = %s, want 2026-12-24", got)
	}
	if delay != 2 {
		t.Fatalf("delay = %d, want 2", delay)
	}
	if len(collided) != 1 {
		t.Fatalf("collided = %d, want 1", len(collided))
	}
}

func TestFallbackAgentPipeline(t *testing.T) {
	svc := NewService(context.Background(), "", "")
	ctx := context.Background()

	ext, err := svc.ExtractScope(ctx, "Deal Rp3.000.000 untuk video company profile 60 detik, maksimal 2x revisi minor.", 150000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if ext.Scope.ContractValue != 3000000 || ext.Scope.RevisionQuota != 2 {
		t.Fatalf("unexpected fallback extract: %+v", ext.Scope)
	}

	proj := models.Project{
		Title:         "Video Company Profile",
		ClientName:    "PT Nusantara",
		RevisionQuota: 2,
		RevisionsUsed: 2,
		ContractValue: 3000000,
		PricingMode:   models.PricingComplexityPercent,
		RateRules:     models.RateRules{MinorPct: 10, ModeratePct: 20, MajorPct: 40, HourlyRate: 150000},
	}
	cls, err := svc.ClassifyRequest(ctx, proj, nil, "Mas sekalian tambah versi vertical Reels + 2 scene ya")
	if err != nil {
		t.Fatal(err)
	}
	if cls.Classification != models.ClassOutOfScope {
		t.Fatalf("classification = %s, want OUT_OF_SCOPE", cls.Classification)
	}
}
