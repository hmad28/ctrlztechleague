package store

import (
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

func strPtr(s string) *string { return &s }
func i64Ptr(n int64) *int64   { return &n }

// DefaultRateCards returns standard Indonesian freelancer rate card presets.
func DefaultRateCards() []models.RateCard {
	now := time.Date(2026, 12, 20, 9, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	return []models.RateCard{
		{
			ID:          1,
			ServiceName: "Video Editing",
			PricingMode: "complexity_percent",
			IsDefault:   true,
			CreatedAt:   now,
			Rules: models.RateRules{
				MinorPct:     10,
				ModeratePct:  20,
				MajorPct:     40,
				MinorFlat:    250000,
				ModerateFlat: 600000,
				MajorFlat:    1200000,
				HourlyRate:   150000,
				DailyRate:    750000,
				MinorExample: "Ganti musik / subtitle minor",
				ModExample:   "Tambah versi vertikal Reels",
				MajorExample: "Syuting ulang / 2 scene baru",
			},
		},
		{
			ID:          2,
			ServiceName: "Web Development",
			PricingMode: "complexity_percent",
			IsDefault:   false,
			CreatedAt:   now,
			Rules: models.RateRules{
				MinorPct:     10,
				ModeratePct:  25,
				MajorPct:     45,
				MinorFlat:    350000,
				ModerateFlat: 1000000,
				MajorFlat:    2200000,
				HourlyRate:   200000,
				DailyRate:    1200000,
				MinorExample: "Ubah copywriting / warna tombol",
				ModExample:   "Tambah section / form integrasi baru",
				MajorExample: "Tambah halaman admin & sistem login",
			},
		},
		{
			ID:          3,
			ServiceName: "Desain Grafis",
			PricingMode: "complexity_percent",
			IsDefault:   false,
			CreatedAt:   now,
			Rules: models.RateRules{
				MinorPct:     10,
				ModeratePct:  20,
				MajorPct:     35,
				MinorFlat:    150000,
				ModerateFlat: 400000,
				MajorFlat:    850000,
				HourlyRate:   75000,
				DailyRate:    500000,
				MinorExample: "Ganti font / penyesuaian layout kecil",
				ModExample:   "Ubah varian ukuran / revisi warna",
				MajorExample: "Ubah konsep total di putaran akhir",
			},
		},
	}
}

func DefaultSettings() models.WorkspaceSettings {
	return models.WorkspaceSettings{
		FullName:                "Raka Pratama",
		StudioName:              "Studio Takar Demo",
		Email:                   "demo@takarin.app",
		WhatsAppBusiness:        "6281200000001",
		Timezone:                "WIB (Asia/Jakarta)",
		DefaultPaymentTerms:     "DP 50% setelah Change Order disetujui, pelunasan maksimal H+3 setelah file final.",
		GoogleCalendarConnected: false,
	}
}

func DefaultCalendarSlots() []models.CalendarSlot {
	return []models.CalendarSlot{
		{ID: 1, Title: "Shooting & Color Grading Klien Kopi Senja", StartDate: "2026-12-23", EndDate: "2026-12-24", Source: "demo_schedule"},
		{ID: 2, Title: "Sprint Redesign Landing Page SaaS", StartDate: "2026-12-25", EndDate: "2026-12-25", Source: "demo_schedule"},
		{ID: 3, Title: "Review & Final Export Kampanye Q4", StartDate: "2026-12-26", EndDate: "2026-12-26", Source: "demo_schedule"},
	}
}

type SeedBundle struct {
	RateCards     []models.RateCard
	Projects      []models.Project
	Messages      []models.ClientMessage
	ChangeOrders  []models.ChangeOrder
	Traces        []models.AgentTrace
	Reminders     []models.Reminder
	CalendarSlots []models.CalendarSlot
	Notifications []models.Notification
	Settings      models.WorkspaceSettings
	DemoUser      models.User
}

func BuildDemoSeed() SeedBundle {
	wib := time.FixedZone("WIB", 7*3600)
	t0 := time.Date(2026, 12, 22, 10, 0, 0, 0, wib)
	tAccepted := time.Date(2026, 12, 22, 16, 55, 0, 0, wib)

	rcs := DefaultRateCards()

	projects := []models.Project{
		{
			ID:              1,
			Slug:            "demo-video-editor",
			RateCardID:      i64Ptr(1),
			RateCardName:    "Video Editing",
			Title:           "Video Company Profile (60 Detik)",
			ClientName:      "PT Nusantara (Fiktif)",
			ClientWhatsApp:  "6281200000002",
			Category:        "Video Editing",
			RawBrief:        "Deal Rp3.000.000 untuk 1 video company profile 60 detik (16:9), color grading & mixing, musik bebas royalti, maksimal 2x revisi minor. Di luar scope: penambahan scene baru, format vertikal Reels/TikTok, voice over tambahan.",
			Deliverables:    []string{"Video Compro 60s (16:9)", "Color Grading & Mixing", "Musik Bebas Royalti"},
			Exclusions:      []string{"Penambahan scene baru", "Format vertikal Reels/TikTok", "Voice over tambahan"},
			RevisionQuota:   2,
			RevisionsUsed:   2,
			PricingMode:     "complexity_percent",
			RateRules:       rcs[0].Rules,
			HourlyRate:      150000,
			InitialDeadline: "2026-12-24",
			ContractValue:   3000000,
			Status:          "active",
			CreatedAt:       t0.Add(-72 * time.Hour),
		},
		{
			ID:              2,
			Slug:            "demo-web-developer",
			RateCardID:      i64Ptr(2),
			RateCardName:    "Web Development",
			Title:           "Redesign Landing Page SaaS",
			ClientName:      "Studio Arka (Fiktif)",
			ClientWhatsApp:  "6281200000003",
			Category:        "Web Development",
			RawBrief:        "Deal Rp5.000.000 untuk desain & coding landing page 5 section responsif, form kontak ke email, maksimal 2x revisi minor. Di luar scope: halaman admin, sistem login/autentikasi, integrasi payment gateway.",
			Deliverables:    []string{"Landing Page 5 Section", "Responsif Mobile & Desktop", "Form Kontak Email"},
			Exclusions:      []string{"Halaman admin dashboard", "Sistem login & register", "Payment gateway"},
			RevisionQuota:   2,
			RevisionsUsed:   2,
			PricingMode:     "complexity_percent",
			RateRules:       rcs[1].Rules,
			HourlyRate:      200000,
			InitialDeadline: "2026-12-27",
			ContractValue:   5000000,
			Status:          "active",
			CreatedAt:       t0.Add(-96 * time.Hour),
		},
		{
			ID:              3,
			Slug:            "demo-desainer-grafis",
			RateCardID:      i64Ptr(3),
			RateCardName:    "Desain Grafis",
			Title:           "Desain Konten Kampanye",
			ClientName:      "Ruang Kreatif (Fiktif)",
			ClientWhatsApp:  "6281200000004",
			Category:        "Desain Grafis",
			RawBrief:        "Deal Rp1.500.000 untuk 3 konsep feed Instagram & 1 template story, maksimal 2x revisi minor warna/teks. Di luar scope: perubahan konsep total setelah ACC moodboard, file cetak ukuran besar.",
			Deliverables:    []string{"3 Konsep Feed IG", "1 Template Story IG", "Export PNG High-Res"},
			Exclusions:      []string{"Ubah konsep total", "File cetak spanduk/billboard"},
			RevisionQuota:   2,
			RevisionsUsed:   1,
			PricingMode:     "complexity_percent",
			RateRules:       rcs[2].Rules,
			HourlyRate:      75000,
			InitialDeadline: "2026-12-26",
			ContractValue:   1500000,
			Status:          "active",
			CreatedAt:       t0.Add(-120 * time.Hour),
		},
	}

	messages := []models.ClientMessage{
		// Project 1: Video Editor
		{
			ID:             1,
			ProjectID:      1,
			Sender:         "client",
			Channel:        "web_demo",
			Content:        "Tolong warna logo di intro dibuat lebih cerah ya.",
			Classification: strPtr("IN_SCOPE"),
			Reasoning:      "Termasuk revisi minor color grading dalam kuota (revisi 2/2 terpakai).",
			CreatedAt:      t0.Add(-5 * time.Hour),
		},
		{
			ID:             2,
			ProjectID:      1,
			Sender:         "client",
			Channel:        "wa_paste",
			Content:        "Sekalian tambah versi Reels + 2 scene baru, deadline tetap.",
			Classification: strPtr("OUT_OF_SCOPE"),
			Reasoning:      "Melanggar batas 2x revisi minor dan termasuk daftar exclusions: 'Penambahan scene baru' serta 'Format vertikal Reels/TikTok'.",
			CreatedAt:      t0.Add(-30 * time.Minute),
		},
		// Project 2: Web Developer
		{
			ID:             3,
			ProjectID:      2,
			Sender:         "client",
			Channel:        "web_demo",
			Content:        "Tombol CTA di hero bisa diganti biru tua sedikit?",
			Classification: strPtr("IN_SCOPE"),
			Reasoning:      "Penyesuaian styling minor pada landing page 5 section (dalam kuota 2/2).",
			CreatedAt:      t0.Add(-20 * time.Hour),
		},
		{
			ID:             4,
			ProjectID:      2,
			Sender:         "client",
			Channel:        "wa_paste",
			Content:        "Mas, boleh sekalian dibikinin halaman admin buat kelola artikel sama sistem loginnya?",
			Classification: strPtr("OUT_OF_SCOPE"),
			Reasoning:      "Permintaan fitur baru di luar brief landing page 5 section (exclusions: halaman admin & sistem login).",
			CreatedAt:      t0.Add(-2 * time.Hour),
		},
		// Project 3: Desainer Grafis
		{
			ID:             5,
			ProjectID:      3,
			Sender:         "client",
			Channel:        "wa_paste",
			Content:        "Kayaknya konsep pastel kurang masuk, bisa ganti total ke gaya brutalist gelap buat semua feed?",
			Classification: strPtr("GRAY_AREA"),
			Reasoning:      "Kuota revisi masih 1/2, namun perubahan arah konsep menyeluruh termasuk area abu-abu / berpotensi di luar brief awal.",
			CreatedAt:      t0.Add(-12 * time.Hour),
		},
	}

	changeOrders := []models.ChangeOrder{
		{
			ID:               1,
			ProjectID:        1,
			ProjectTitle:     projects[0].Title,
			ClientName:       projects[0].ClientName,
			SourceMessageID:  i64Ptr(2),
			DocumentNumber:   "CO-2026-001",
			Summary:          "Penambahan versi vertikal Reels & 2 scene baru di luar kesepakatan awal.",
			ComplexityTier:   "moderate",
			EstimatedHours:   4,
			AdditionalFee:    600000,
			ProposedDeadline: "2026-12-26",
			Tone:             "warm",
			DraftedMessage:   "Halo Pak/Bu, karena revisi 2x sudah terpakai dan ada tambahan Reels + 2 scene baru, biayanya Rp600.000 dengan target 26 Des ya.",
			GateDecision:     "pending",
			ApprovalToken:    "tk_8f92a4c1d7e3",
			ClientStatus:     "waiting",
			CreatedAt:        t0.Add(-25 * time.Minute),
		},
		{
			ID:               2,
			ProjectID:        2,
			ProjectTitle:     projects[1].Title,
			ClientName:       projects[1].ClientName,
			SourceMessageID:  i64Ptr(4),
			DocumentNumber:   "CO-2026-010",
			Summary:          "Penambahan halaman admin dashboard & sistem login/autentikasi pengguna.",
			ComplexityTier:   "major",
			EstimatedHours:   10,
			AdditionalFee:    850000,
			ProposedDeadline: "2026-12-31",
			Tone:             "neutral",
			DraftedMessage:   "Halo tim Studio Arka, penambahan halaman admin & sistem login berada di luar lingkup landing page 5 section awal. Estimasi tambahan biayanya Rp850.000 dengan penyesuaian deadline ke 31 Des 2026.",
			GateDecision:     "pending",
			ApprovalToken:    "tk_4b71e9a2c8d5",
			ClientStatus:     "waiting",
			CreatedAt:        t0.Add(-90 * time.Minute),
		},
		{
			ID:                3,
			ProjectID:         3,
			ProjectTitle:      projects[2].Title,
			ClientName:        projects[2].ClientName,
			SourceMessageID:   i64Ptr(5),
			DocumentNumber:    "CO-2026-008",
			Summary:           "Ubah konsep visual menyeluruh ke gaya dark brutalist pada 3 feed IG.",
			ComplexityTier:    "moderate",
			EstimatedHours:    3.5,
			AdditionalFee:     400000,
			ProposedDeadline:  "2026-12-28",
			Tone:              "warm",
			DraftedMessage:    "Halo kak dari Ruang Kreatif, terima kasih masukannya! Karena perubahan arah konsep total di luar moodboard awal, kami buatkan change order Rp400.000 dengan estimasi selesai 28 Des 2026 ya.",
			GateDecision:      "approved_to_bill",
			ApprovalToken:     "tk_2d93c1f5e6a4",
			ClientStatus:      "accepted",
			ClientNote:        "Oke siap kak, lanjut sesuai konsep baru ya.",
			ClientRespondedAt: &tAccepted,
			CreatedAt:         t0.Add(-48 * time.Hour),
		},
		{
			ID:                4,
			ProjectID:         1,
			ProjectTitle:      projects[0].Title,
			ClientName:        projects[0].ClientName,
			SourceMessageID:   nil,
			DocumentNumber:    "CO-2026-009",
			Summary:           "Tambahan subtitle bahasa Inggris & versi teaser 15 detik.",
			ComplexityTier:    "moderate",
			EstimatedHours:    4,
			AdditionalFee:     600000,
			ProposedDeadline:  "2026-12-24",
			Tone:              "warm",
			DraftedMessage:    "Halo Pak/Bu, berikut ringkasan tambahan subtitle Inggris & teaser 15 detik sebesar Rp600.000.",
			GateDecision:      "approved_to_bill",
			ApprovalToken:     "tk_9c34a7b1d2e8",
			ClientStatus:      "accepted",
			ClientNote:        "Disetujui, terima kasih Raka.",
			ClientRespondedAt: &tAccepted,
			CreatedAt:         t0.Add(-36 * time.Hour),
		},
	}

	traces := []models.AgentTrace{
		{
			ID: 1, ProjectID: 1, MessageID: i64Ptr(2), StepOrder: 1,
			ToolName: "classify_request",
			Input:    map[string]any{"message": "Sekalian tambah versi Reels + 2 scene baru, deadline tetap.", "revisions_used": "2/2"},
			Output:   map[string]any{"classification": "OUT_OF_SCOPE", "confidence": 0.94, "matched_clause": "Melanggar batas 2x revisi & exclusion Reels/scene baru"},
			Status:   "done", Duration: 420, CreatedAt: t0.Add(-29 * time.Minute),
		},
		{
			ID: 2, ProjectID: 1, MessageID: i64Ptr(2), StepOrder: 2,
			ToolName: "estimate_cost",
			Input:    map[string]any{"pricing_mode": "complexity_percent", "contract_value": 3000000, "tier": "moderate (20%)"},
			Output:   map[string]any{"summary": "Bobot Sedang (20% × Rp3jt) = Rp600.000", "additional_fee": 600000, "estimated_hours": 4},
			Status:   "done", Duration: 310, CreatedAt: t0.Add(-28 * time.Minute),
		},
		{
			ID: 3, ProjectID: 1, MessageID: i64Ptr(2), StepOrder: 3,
			ToolName: "read_calendar",
			Input:    map[string]any{"source": "demo_schedule", "estimated_hours": 4, "current_deadline": "2026-12-24"},
			Output:   map[string]any{"conflict": "23–24 Des", "suggested_new_deadline": "2026-12-26", "delay_days": 2, "summary": "Bentrok 23–24 Des · Usulan: 26 Des (+2 hari)"},
			Status:   "done", Duration: 195, CreatedAt: t0.Add(-27 * time.Minute),
		},
		{
			ID: 4, ProjectID: 1, MessageID: i64Ptr(2), StepOrder: 4,
			ToolName: "approval_gate",
			Input:    map[string]any{"document_number": "CO-2026-001", "auto_send": false},
			Output:   map[string]any{"status": "Tahan kirim hingga kamu Setuju", "waiting_human": true},
			Status:   "waiting_approval", Duration: 0, CreatedAt: t0.Add(-26 * time.Minute),
		},
		// Project 2 traces
		{
			ID: 5, ProjectID: 2, MessageID: i64Ptr(4), StepOrder: 1,
			ToolName: "classify_request",
			Input:    map[string]any{"message": "Mas, boleh sekalian dibikinin halaman admin buat kelola artikel sama sistem loginnya?", "revisions_used": "2/2"},
			Output:   map[string]any{"classification": "OUT_OF_SCOPE", "confidence": 0.97, "matched_clause": "Exclusion: Halaman admin dashboard & sistem login"},
			Status:   "done", Duration: 380, CreatedAt: t0.Add(-95 * time.Minute),
		},
		{
			ID: 6, ProjectID: 2, MessageID: i64Ptr(4), StepOrder: 2,
			ToolName: "estimate_cost",
			Input:    map[string]any{"pricing_mode": "complexity_percent", "contract_value": 5000000, "tier": "major"},
			Output:   map[string]any{"summary": "Estimasi revisi admin & login = Rp850.000", "additional_fee": 850000, "estimated_hours": 10},
			Status:   "done", Duration: 290, CreatedAt: t0.Add(-94 * time.Minute),
		},
		{
			ID: 7, ProjectID: 2, MessageID: i64Ptr(4), StepOrder: 3,
			ToolName: "read_calendar",
			Input:    map[string]any{"source": "demo_schedule", "estimated_hours": 10, "current_deadline": "2026-12-27"},
			Output:   map[string]any{"suggested_new_deadline": "2026-12-31", "delay_days": 4, "summary": "Usulan deadline baru: 31 Des (+4 hari)"},
			Status:   "done", Duration: 210, CreatedAt: t0.Add(-93 * time.Minute),
		},
		{
			ID: 8, ProjectID: 2, MessageID: i64Ptr(4), StepOrder: 4,
			ToolName: "approval_gate",
			Input:    map[string]any{"document_number": "CO-2026-010", "auto_send": false},
			Output:   map[string]any{"status": "Tahan kirim hingga kamu Setuju", "waiting_human": true},
			Status:   "waiting_approval", Duration: 0, CreatedAt: t0.Add(-92 * time.Minute),
		},
		// Project 3 traces
		{
			ID: 9, ProjectID: 3, MessageID: i64Ptr(5), StepOrder: 1,
			ToolName: "classify_request",
			Input:    map[string]any{"message": "Kayaknya konsep pastel kurang masuk, bisa ganti total ke gaya brutalist gelap buat semua feed?"},
			Output:   map[string]any{"classification": "GRAY_AREA", "confidence": 0.78, "matched_clause": "Perubahan konsep total di luar moodboard"},
			Status:   "done", Duration: 410, CreatedAt: t0.Add(-49 * time.Hour),
		},
		{
			ID: 10, ProjectID: 3, MessageID: i64Ptr(5), StepOrder: 2,
			ToolName: "estimate_cost",
			Input:    map[string]any{"pricing_mode": "complexity_percent", "contract_value": 1500000, "tier": "moderate"},
			Output:   map[string]any{"summary": "Bobot Sedang = Rp400.000", "additional_fee": 400000, "estimated_hours": 3.5},
			Status:   "done", Duration: 260, CreatedAt: t0.Add(-49 * time.Hour),
		},
		{
			ID: 11, ProjectID: 3, MessageID: i64Ptr(5), StepOrder: 3,
			ToolName: "create_approval_link",
			Input:    map[string]any{"change_order": "CO-2026-008"},
			Output:   map[string]any{"approval_token": "tk_2d93c1f5e6a4", "url": "/approve/tk_2d93c1f5e6a4"},
			Status:   "done", Duration: 110, CreatedAt: t0.Add(-48 * time.Hour),
		},
	}

	reminders := []models.Reminder{
		{ID: 1, ChangeOrderID: 3, Label: "H+1", ScheduledFor: t0.Add(24 * time.Hour), DraftMessage: "Halo kak, sekadar follow-up tautan persetujuan CO-2026-008 ya.", Status: "sent_approved"},
		{ID: 2, ChangeOrderID: 3, Label: "H+3", ScheduledFor: t0.Add(72 * time.Hour), DraftMessage: "Pengingat deadline & DP 50% untuk CO-2026-008.", Status: "scheduled"},
		{ID: 3, ChangeOrderID: 3, Label: "H+7", ScheduledFor: t0.Add(168 * time.Hour), DraftMessage: "Konfirmasi final sebelum arsip dokumen CO-2026-008.", Status: "scheduled"},
	}

	notifications := []models.Notification{
		{
			ID: 1, ProjectID: i64Ptr(1),
			Title:       "Permintaan di luar scope terdeteksi — Video Company Profile",
			Body:        "PT Nusantara meminta versi vertikal Reels + 2 scene baru (+Rp600.000).",
			Kind:        "alert",
			ActionLabel: "Buka Workspace",
			ActionHref:  "/projects/demo-video-editor",
			IsRead:      false,
			CreatedAt:   t0.Add(-8 * time.Minute),
		},
		{
			ID: 2, ProjectID: i64Ptr(1),
			Title:       "Change Order CO-2026-009 disetujui oleh PT Nusantara",
			Body:        "Tambahan biaya Rp600.000 dan deadline baru 24 Des 2026 telah disetujui klien.",
			Kind:        "success",
			ActionLabel: "Lihat Detail",
			ActionHref:  "/projects/demo-video-editor",
			IsRead:      false,
			CreatedAt:   t0.Add(-1 * time.Hour),
		},
		{
			ID: 3, ProjectID: i64Ptr(2),
			Title:       "Jadwal pengingat pembayaran DP untuk Studio Arka",
			Body:        "Pengingat otomatis H+1 siap dikirim via WhatsApp untuk CO-2026-010.",
			Kind:        "info",
			ActionLabel: "Buka Workspace",
			ActionHref:  "/projects/demo-web-developer",
			IsRead:      true,
			CreatedAt:   t0.Add(-3 * time.Hour),
		},
		{
			ID: 4, ProjectID: i64Ptr(3),
			Title:       "Ruang Kreatif meminta diskusi ulang deadline",
			Body:        "Catatan klien: \"Bisa geser ke 25 Des sore kak? Kami butuh untuk promo akhir tahun.\"",
			Kind:        "alert",
			ActionLabel: "Buka Chat",
			ActionHref:  "/projects/demo-desainer-grafis",
			IsRead:      true,
			CreatedAt:   t0.Add(-24 * time.Hour),
		},
		{
			ID: 5, ProjectID: i64Ptr(1),
			Title:       "Kuota revisi minor (2/2) terpakai — Video Company Profile",
			Body:        "Kuota revisi untuk PT Nusantara habis. Permintaan berikutnya masuk antrean Change Order.",
			Kind:        "info",
			ActionLabel: "",
			ActionHref:  "",
			IsRead:      true,
			CreatedAt:   t0.Add(-48 * time.Hour),
		},
	}

	return SeedBundle{
		RateCards:     rcs,
		Projects:      projects,
		Messages:      messages,
		ChangeOrders:  changeOrders,
		Traces:        traces,
		Reminders:     reminders,
		CalendarSlots: DefaultCalendarSlots(),
		Notifications: notifications,
		Settings:      DefaultSettings(),
		DemoUser: models.User{
			ID:         1,
			FullName:   "Raka Pratama",
			StudioName: "Studio Takar Demo",
			Email:      "demo@takarin.app",
			IsDemo:     true,
			CreatedAt:  t0.Add(-168 * time.Hour),
		},
	}
}
