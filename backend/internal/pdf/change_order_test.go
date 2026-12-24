package pdf

import (
	"bytes"
	"testing"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

func TestRenderChangeOrderPDF(t *testing.T) {
	now := time.Now()
	settings := models.WorkspaceSettings{
		FullName:            "Raka Pratama",
		StudioName:          "Studio Takar Demo",
		Email:               "demo@takarin.app",
		WhatsAppBusiness:    "6281200000001",
		DefaultPaymentTerms: "Pelunasan H+3 setelah approval.",
	}
	project := models.Project{
		Title:           "Video Company Profile",
		ClientName:      "PT Nusantara (Fiktif)",
		Category:        "Video Editing",
		RevisionQuota:   2,
		RevisionsUsed:   2,
		ContractValue:   3000000,
		InitialDeadline: "2026-12-22",
	}
	co := models.ChangeOrder{
		ID:                1,
		DocumentNumber:    "CO-2026-001",
		Summary:           "Tambah 2 scene + adaptasi format vertikal Reels",
		ComplexityTier:    "moderate",
		EstimatedHours:    4,
		AdditionalFee:     600000,
		ProposedDeadline:  "2026-12-24",
		ClientStatus:      "accepted",
		ClientRespondedAt: &now,
		CreatedAt:         now,
	}

	out, err := RenderChangeOrder(co, project, settings)
	if err != nil {
		t.Fatalf("RenderChangeOrder failed: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("expected valid PDF header, got %q", string(out[:min(len(out), 16)]))
	}
}
