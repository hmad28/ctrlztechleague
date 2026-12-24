package pdf

import (
	"fmt"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"github.com/johnfercher/maroto/v2"
	"github.com/johnfercher/maroto/v2/pkg/components/col"
	"github.com/johnfercher/maroto/v2/pkg/components/line"
	"github.com/johnfercher/maroto/v2/pkg/components/row"
	"github.com/johnfercher/maroto/v2/pkg/components/text"
	"github.com/johnfercher/maroto/v2/pkg/config"
	"github.com/johnfercher/maroto/v2/pkg/consts/align"
	"github.com/johnfercher/maroto/v2/pkg/consts/fontstyle"
	"github.com/johnfercher/maroto/v2/pkg/consts/pagesize"
	"github.com/johnfercher/maroto/v2/pkg/props"
)

// RenderChangeOrder generates an official Takar.in Change Order PDF on-demand in memory.
func RenderChangeOrder(co models.ChangeOrder, project models.Project, settings models.WorkspaceSettings) ([]byte, error) {
	cfg := config.NewBuilder().
		WithPageSize(pagesize.A4).
		WithLeftMargin(14).
		WithRightMargin(14).
		WithTopMargin(14).
		WithBottomMargin(14).
		Build()

	m := maroto.New(cfg)

	primaryBlue := &props.Color{Red: 29, Green: 99, Blue: 237}
	slateDark := &props.Color{Red: 15, Green: 23, Blue: 42}
	slateMuted := &props.Color{Red: 100, Green: 116, Blue: 139}
	softBg := &props.Color{Red: 239, Green: 246, Blue: 255}
	greenDark := &props.Color{Red: 5, Green: 150, Blue: 105}

	// Header
	m.AddRows(
		row.New(14).Add(
			col.New(7).Add(
				text.New("Takar.in", props.Text{Size: 18, Style: fontstyle.Bold, Color: primaryBlue}),
				text.New("CHANGE ORDER / ADDENDUM RESMI", props.Text{Top: 8, Size: 8, Style: fontstyle.Bold, Color: slateMuted}),
			),
			col.New(5).Add(
				text.New(co.DocumentNumber, props.Text{Size: 13, Style: fontstyle.Bold, Align: align.Right, Color: slateDark}),
				text.New("Terbit: "+formatTimeID(co.CreatedAt), props.Text{Top: 7, Size: 8, Align: align.Right, Color: slateMuted}),
			),
		),
	)
	m.AddRows(line.NewRow(4))

	// Studio & Client Info
	m.AddRows(
		row.New(20).Add(
			col.New(6).Add(
				text.New("DARI (FREELANCER / STUDIO)", props.Text{Size: 7.5, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(settings.StudioName, props.Text{Top: 5, Size: 11, Style: fontstyle.Bold, Color: slateDark}),
				text.New(settings.FullName+" · WA "+settings.WhatsAppBusiness, props.Text{Top: 11, Size: 8.5, Color: slateMuted}),
			),
			col.New(6).Add(
				text.New("KEPADA (KLIEN)", props.Text{Size: 7.5, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(project.ClientName, props.Text{Top: 5, Size: 11, Style: fontstyle.Bold, Color: slateDark}),
				text.New("Proyek: "+project.Title, props.Text{Top: 11, Size: 8.5, Color: slateMuted}),
			),
		),
	)

	// Project Context Box
	m.AddRows(
		row.New(18).WithStyle(&props.Cell{BackgroundColor: softBg}).Add(
			col.New(4).Add(
				text.New("KONTRAK AWAL", props.Text{Top: 3, Left: 3, Size: 7, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(store.FormatRupiah(project.ContractValue), props.Text{Top: 8.5, Left: 3, Size: 10.5, Style: fontstyle.Bold, Color: slateDark}),
			),
			col.New(4).Add(
				text.New("KUOTA REVISI AWAL", props.Text{Top: 3, Size: 7, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(fmt.Sprintf("%d / %d Terpakai", project.RevisionsUsed, project.RevisionQuota), props.Text{Top: 8.5, Size: 10.5, Style: fontstyle.Bold, Color: slateDark}),
			),
			col.New(4).Add(
				text.New("DEADLINE AWAL", props.Text{Top: 3, Size: 7, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(store.FormatDateIDShort(project.InitialDeadline), props.Text{Top: 8.5, Size: 10.5, Style: fontstyle.Bold, Color: slateDark}),
			),
		),
	)

	m.AddRows(row.New(6))

	// Change Request Details
	m.AddRows(
		row.New(7).Add(
			col.New(12).Add(
				text.New("RINCIAN PERMINTAAN TAMBAHAN (DI LUAR SCOPE AWAL)", props.Text{Size: 8.5, Style: fontstyle.Bold, Color: primaryBlue}),
			),
		),
		row.New(16).Add(
			col.New(12).Add(
				text.New(co.Summary, props.Text{Top: 2, Size: 10, Color: slateDark}),
			),
		),
	)

	// Table Header
	m.AddRows(
		row.New(9).WithStyle(&props.Cell{BackgroundColor: primaryBlue}).Add(
			col.New(5).Add(text.New("Komponen", props.Text{Top: 2, Left: 3, Size: 8.5, Style: fontstyle.Bold, Color: &props.WhiteColor})),
			col.New(3).Add(text.New("Bobot / Estimasi", props.Text{Top: 2, Size: 8.5, Style: fontstyle.Bold, Color: &props.WhiteColor})),
			col.New(4).Add(text.New("Biaya Tambahan", props.Text{Top: 2, Right: 3, Size: 8.5, Style: fontstyle.Bold, Align: align.Right, Color: &props.WhiteColor})),
		),
		row.New(14).Add(
			col.New(5).Add(text.New("Pekerjaan tambahan sesuai permintaan klien", props.Text{Top: 3, Left: 3, Size: 9, Color: slateDark})),
			col.New(3).Add(text.New(fmt.Sprintf("%s (±%.1f jam)", store.TierLabelID(co.ComplexityTier), co.EstimatedHours), props.Text{Top: 3, Size: 9, Color: slateMuted})),
			col.New(4).Add(text.New(store.FormatRupiah(co.AdditionalFee), props.Text{Top: 3, Right: 3, Size: 10.5, Style: fontstyle.Bold, Align: align.Right, Color: primaryBlue})),
		),
	)

	m.AddRows(line.NewRow(4))

	// Total & New Deadline Summary
	delayDays := store.DaysBetween(project.InitialDeadline, co.ProposedDeadline)
	delayText := ""
	if delayDays > 0 {
		delayText = fmt.Sprintf(" (+%d hari)", delayDays)
	}
	m.AddRows(
		row.New(18).WithStyle(&props.Cell{BackgroundColor: softBg}).Add(
			col.New(6).Add(
				text.New("PENYESUAIAN DEADLINE BARU", props.Text{Top: 3, Left: 3, Size: 7.5, Style: fontstyle.Bold, Color: slateMuted}),
				text.New(store.FormatDateIDShort(co.ProposedDeadline)+delayText, props.Text{Top: 9, Left: 3, Size: 11.5, Style: fontstyle.Bold, Color: slateDark}),
			),
			col.New(6).Add(
				text.New("TOTAL BIAYA TAMBAHAN", props.Text{Top: 3, Right: 3, Size: 7.5, Style: fontstyle.Bold, Align: align.Right, Color: slateMuted}),
				text.New(store.FormatRupiah(co.AdditionalFee), props.Text{Top: 8.5, Right: 3, Size: 13, Style: fontstyle.Bold, Align: align.Right, Color: primaryBlue}),
			),
		),
	)

	m.AddRows(row.New(8))

	// Client Approval Status
	statusLabel := "MENUNGGU PERSETUJUAN KLIEN"
	statusDetail := "Tautan persetujuan digital telah diterbitkan oleh freelancer melalui Human Approval Gate Takar.in."
	statusColor := slateDark
	if co.ClientStatus == "accepted" {
		statusLabel = "DISETUJUI OLEH KLIEN"
		statusColor = greenDark
		if co.ClientRespondedAt != nil {
			statusDetail = "Persetujuan tercatat pada " + formatTimeID(*co.ClientRespondedAt) + " WIB."
		}
		if co.ClientNote != "" {
			statusDetail += " Catatan klien: \"" + co.ClientNote + "\""
		}
	} else if co.ClientStatus == "declined" {
		statusLabel = "KLIEN MEMINTA DISKUSI ULANG"
		if co.ClientNote != "" {
			statusDetail = "Catatan klien: \"" + co.ClientNote + "\""
		}
	}

	m.AddRows(
		row.New(20).Add(
			col.New(12).Add(
				text.New("STATUS PERSETUJUAN: "+statusLabel, props.Text{Size: 9, Style: fontstyle.Bold, Color: statusColor}),
				text.New(statusDetail, props.Text{Top: 6, Size: 8.5, Color: slateMuted}),
			),
		),
	)

	m.AddRows(line.NewRow(4))

	// Payment Terms & Footer
	terms := settings.DefaultPaymentTerms
	if terms == "" {
		terms = "DP 50% setelah Change Order disetujui, pelunasan maksimal H+3."
	}
	m.AddRows(
		row.New(14).Add(
			col.New(12).Add(
				text.New("Syarat Pembayaran: "+terms, props.Text{Size: 8.5, Color: slateDark}),
				text.New("Dokumen ini dibuat on-demand oleh Takar.in (AI Human-in-the-Loop Scope Guardian) · Tim ctrlz Tech League 2026.", props.Text{Top: 6, Size: 7.5, Color: slateMuted}),
			),
		),
	)

	doc, err := m.Generate()
	if err != nil {
		return nil, fmt.Errorf("generate pdf: %w", err)
	}
	return doc.GetBytes(), nil
}

func formatTimeID(t time.Time) string {
	wib := time.FixedZone("WIB", 7*3600)
	lt := t.In(wib)
	months := [...]string{"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return fmt.Sprintf("%d %s %d, %02d:%02d", lt.Day(), months[int(lt.Month())], lt.Year(), lt.Hour(), lt.Minute())
}
