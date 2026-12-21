package pdf

import (
	"fmt"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/line"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/consts/pagesize"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

// RenderChangeOrderPDF menghasilkan file PDF Change Order secara on-demand (tanpa menulis ke disk).
func RenderChangeOrderPDF(profile models.StudioProfile, proj models.Project, co models.ChangeOrder) ([]byte, error) {
	cfg := config.NewBuilder().
		WithPageSize(pagesize.A4).
		WithLeftMargin(16).
		WithTopMargin(16).
		WithRightMargin(16).
		WithBottomMargin(16).
		WithTitle("Change Order - "+docNumOrFallback(co), true).
		WithAuthor(profile.StudioName, true).
		Build()

	m := maroto.New(cfg)

	slate := &props.Color{Red: 30, Green: 41, Blue: 59}
	muted := &props.Color{Red: 100, Green: 116, Blue: 139}
	accent := &props.Color{Red: 15, Green: 118, Blue: 110}

	docNum := docNumOrFallback(co)
	issuedDate := co.CreatedAt.Format("02 Jan 2006")
	if co.CreatedAt.IsZero() {
		issuedDate = time.Now().Format("02 Jan 2006")
	}

	m.AddRows(
		row.New(10).Add(
			text.NewCol(7, sanitizePDF(profile.StudioName), props.Text{
				Size:  16,
				Style: fontstyle.Bold,
				Color: slate,
			}),
			text.NewCol(5, "CHANGE ORDER", props.Text{
				Size:  16,
				Style: fontstyle.Bold,
				Align: align.Right,
				Color: accent,
			}),
		),
		row.New(6).Add(
			text.NewCol(7, sanitizePDF(fmt.Sprintf("%s | %s", profile.OwnerName, profile.Email)), props.Text{
				Size:  9,
				Color: muted,
			}),
			text.NewCol(5, fmt.Sprintf("No: %s  |  Terbit: %s", docNum, issuedDate), props.Text{
				Size:  9,
				Align: align.Right,
				Color: muted,
			}),
		),
		line.NewRow(4),
	)

	// Informasi Proyek & Klien
	initDeadline := "-"
	if proj.InitialDeadline != nil && *proj.InitialDeadline != "" {
		initDeadline = *proj.InitialDeadline
	}
	propDeadline := initDeadline
	if co.ProposedDeadline != nil && *co.ProposedDeadline != "" {
		propDeadline = *co.ProposedDeadline
	}

	m.AddAutoRow(
		text.NewCol(6, "RINGKASAN KESEPAKATAN AWAL", props.Text{Size: 9, Style: fontstyle.Bold, Color: accent, Top: 3}),
		text.NewCol(6, "KEPADA KLIEN", props.Text{Size: 9, Style: fontstyle.Bold, Color: accent, Top: 3}),
	)
	m.AddAutoRow(
		text.NewCol(6, sanitizePDF(fmt.Sprintf("Proyek: %s\nNilai Kontrak Awal: %s\nKuota Revisi: %d/%d terpakai\nDeadline Awal: %s",
			proj.Title, agent.FormatIDR(proj.ContractValue), proj.RevisionsUsed, proj.RevisionQuota, initDeadline)),
			props.Text{Size: 9.5, Color: slate, Top: 2, VerticalPadding: 1.2}),
		text.NewCol(6, sanitizePDF(fmt.Sprintf("Nama Klien: %s\nKategori Jasa: %s\nStatus Dokumen: %s",
			proj.ClientName, proj.Category, statusLabelID(co.ClientStatus))),
			props.Text{Size: 9.5, Color: slate, Top: 2, VerticalPadding: 1.2}),
	)

	m.AddRows(line.NewRow(5))

	// Detail Perubahan (Change Order)
	tierLabel := "Sedang"
	if co.ComplexityTier != nil {
		switch *co.ComplexityTier {
		case models.TierMinor:
			tierLabel = "Ringan"
		case models.TierMajor:
			tierLabel = "Berat"
		}
	}

	m.AddAutoRow(
		text.NewCol(12, "RINCIAN PENAMBAHAN PEKERJAAN (SCOPE ADDENDUM)", props.Text{
			Size:  10,
			Style: fontstyle.Bold,
			Color: accent,
			Top:   2,
		}),
	)
	m.AddAutoRow(
		text.NewCol(12, sanitizePDF(co.Summary), props.Text{
			Size:  10,
			Style: fontstyle.Bold,
			Color: slate,
			Top:   2,
			Bottom: 2,
		}),
	)

	m.AddRows(
		row.New(8).Add(
			text.NewCol(4, "Komponen", props.Text{Size: 9, Style: fontstyle.Bold, Color: muted}),
			text.NewCol(4, "Detail", props.Text{Size: 9, Style: fontstyle.Bold, Color: muted}),
			text.NewCol(4, "Nilai / Jadwal", props.Text{Size: 9, Style: fontstyle.Bold, Align: align.Right, Color: muted}),
		),
		line.NewRow(2),
		row.New(8).Add(
			text.NewCol(4, "Bobot & Estimasi Waktu", props.Text{Size: 9.5, Color: slate}),
			text.NewCol(4, fmt.Sprintf("Tingkat %s (+/- %.1f jam kerja)", tierLabel, co.EstimatedHours), props.Text{Size: 9.5, Color: slate}),
			text.NewCol(4, agent.FormatIDR(co.AdditionalFee), props.Text{Size: 9.5, Style: fontstyle.Bold, Align: align.Right, Color: slate}),
		),
		row.New(8).Add(
			text.NewCol(4, "Penyesuaian Deadline", props.Text{Size: 9.5, Color: slate}),
			text.NewCol(4, fmt.Sprintf("%s -> %s", initDeadline, propDeadline), props.Text{Size: 9.5, Color: slate}),
			text.NewCol(4, "Jadwal Baru", props.Text{Size: 9.5, Align: align.Right, Color: muted}),
		),
		line.NewRow(3),
		row.New(10).Add(
			text.NewCol(8, "TOTAL BIAYA TAMBAHAN CHANGE ORDER", props.Text{Size: 10.5, Style: fontstyle.Bold, Color: slate, Top: 2}),
			text.NewCol(4, agent.FormatIDR(co.AdditionalFee), props.Text{Size: 12, Style: fontstyle.Bold, Align: align.Right, Color: accent, Top: 1.5}),
		),
		line.NewRow(4),
	)

	// Catatan Pembayaran & Jejak Persetujuan
	m.AddAutoRow(
		text.NewCol(12, "KETENTUAN & JEJAK PERSETUJUAN", props.Text{Size: 9.5, Style: fontstyle.Bold, Color: accent, Top: 2}),
	)
	m.AddAutoRow(
		text.NewCol(12, sanitizePDF("Ketentuan Pembayaran: "+profile.PaymentTerms), props.Text{Size: 9, Color: slate, Top: 2}),
	)

	approvalLine := "Status Persetujuan Klien: Menunggu konfirmasi klien melalui tautan persetujuan digital."
	if co.ClientRespondedAt != nil {
		approvalLine = fmt.Sprintf("Status Persetujuan Klien: %s pada %s (%s)",
			statusLabelID(co.ClientStatus),
			co.ClientRespondedAt.Format("02 Jan 2006 15:04 MST"),
			co.ClientStatus,
		)
	}
	m.AddAutoRow(
		text.NewCol(12, sanitizePDF(approvalLine), props.Text{Size: 9, Style: fontstyle.Bold, Color: slate, Top: 2}),
	)
	if co.ClientNote != nil && strings.TrimSpace(*co.ClientNote) != "" {
		m.AddAutoRow(
			text.NewCol(12, sanitizePDF("Catatan Klien: "+*co.ClientNote), props.Text{Size: 9, Color: muted, Top: 2}),
		)
	}

	m.AddAutoRow(
		text.NewCol(12, "Dokumen ini diterbitkan melalui Takar.in setelah disetujui oleh freelancer (Human-in-the-Loop Approval Gate).", props.Text{
			Size:  8,
			Color: muted,
			Top:   8,
		}),
	)

	doc, err := m.Generate()
	if err != nil {
		return nil, err
	}
	return doc.GetBytes(), nil
}

func docNumOrFallback(co models.ChangeOrder) string {
	if co.DocumentNumber != nil && *co.DocumentNumber != "" {
		return *co.DocumentNumber
	}
	return fmt.Sprintf("CO-DRAFT-%d", co.ID)
}

func statusLabelID(status string) string {
	switch status {
	case "accepted":
		return "Disetujui Klien"
	case "declined":
		return "Perlu Diskusi Ulang"
	default:
		return "Menunggu Persetujuan Klien"
	}
}

func sanitizePDF(s string) string {
	replacer := strings.NewReplacer(
		"→", "->",
		"↔", "<->",
		"±", "+/-",
		"—", "-",
		"–", "-",
		"“", "\"",
		"”", "\"",
		"’", "'",
	)
	out := replacer.Replace(s)
	var b strings.Builder
	for _, r := range out {
		if r == '\n' || r == '\t' || (r >= 32 && r <= 255) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
