package pdf

import (
	"bytes"
	"testing"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

func TestRenderChangeOrderPDF(t *testing.T) {
	docNum := "CO-2026-001"
	tier := models.TierModerate
	initDate := "2026-12-22"
	propDate := "2026-12-24"
	now := time.Now()

	out, err := RenderChangeOrderPDF(
		models.StudioProfile{
			StudioName:   "Studio Takar Demo",
			OwnerName:    "Raka Pratama",
			Email:        "demo@takarin.app",
			PaymentTerms: "Pelunasan H+3 setelah approval.",
		},
		models.Project{
			Title:           "Video Company Profile",
			ClientName:      "PT Nusantara (Fiktif)",
			Category:        "Video Editing",
			RevisionQuota:   2,
			RevisionsUsed:   2,
			ContractValue:   3000000,
			InitialDeadline: &initDate,
		},
		models.ChangeOrder{
			ID:                1,
			DocumentNumber:    &docNum,
			Summary:           "Tambah 2 scene + adaptasi format vertikal Reels",
			ComplexityTier:    &tier,
			EstimatedHours:    4,
			AdditionalFee:     600000,
			ProposedDeadline:  &propDate,
			ClientStatus:      "accepted",
			ClientRespondedAt: &now,
			CreatedAt:         now,
		},
	)
	if err != nil {
		t.Fatalf("RenderChangeOrderPDF failed: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("expected valid PDF header, got %q", string(out[:min(len(out), 16)]))
	}
}
