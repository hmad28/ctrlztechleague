package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"google.golang.org/genai"
)

type Service struct {
	client *genai.Client
	model  string
}

func NewService(ctx context.Context, apiKey, model string) *Service {
	if model == "" {
		model = "gemini-3.5-flash-lite"
	}
	var client *genai.Client
	if strings.TrimSpace(apiKey) != "" {
		if c, err := genai.NewClient(ctx, &genai.ClientConfig{
			APIKey:  apiKey,
			Backend: genai.BackendGeminiAPI,
		}); err == nil {
			client = c
		}
	}
	return &Service{client: client, model: model}
}

func (s *Service) HasLLM() bool {
	return s.client != nil
}

// --- Tool 1: extract_scope ---

type ExtractScopeResult struct {
	Scope  models.ExtractedScope `json:"scope"`
	Source string                `json:"source"` // "gemini" | "heuristic_fallback"
}

func (s *Service) ExtractScope(ctx context.Context, rawBrief string, hourlyRate, contractValue int64) (ExtractScopeResult, error) {
	if s.client != nil {
		res, err := s.extractScopeWithGemini(ctx, rawBrief, hourlyRate, contractValue)
		if err == nil {
			return ExtractScopeResult{Scope: res, Source: "gemini"}, nil
		}
		log.Printf("gemini extract_scope fallback: %v", err)
	}
	return ExtractScopeResult{
		Scope:  extractScopeFallback(rawBrief, hourlyRate, contractValue),
		Source: "heuristic_fallback",
	}, nil
}

func (s *Service) extractScopeWithGemini(ctx context.Context, rawBrief string, hourlyRate, contractValue int64) (models.ExtractedScope, error) {
	prompt := fmt.Sprintf(`Kamu adalah asisten manajemen proyek freelancer Indonesia (Takar.in).
Ekstrak kesepakatan kerja dari teks brief/chat deal awal berikut menjadi struktur JSON yang rapi.
Gunakan Bahasa Indonesia yang jelas dan singkat.
Catatan input user: tarif per jam = %d, nilai kontrak awal = %d (jika di brief ada nominal lebih jelas dan input 0, ambil dari brief).
Jika tanggal deadline tidak disebut di brief, isi initial_deadline dengan "%s".

Teks brief/chat awal:
"""
%s
"""`, hourlyRate, contractValue, time.Now().AddDate(0, 0, 7).Format("2006-01-02"), rawBrief)

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"title":            {Type: genai.TypeString},
			"category":         {Type: genai.TypeString},
			"deliverables":     {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeString}},
			"revision_quota":   {Type: genai.TypeInteger},
			"excluded_items":   {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeString}},
			"initial_deadline": {Type: genai.TypeString, Description: "Format YYYY-MM-DD"},
			"contract_value":   {Type: genai.TypeInteger},
			"summary":          {Type: genai.TypeString},
		},
		Required: []string{"title", "category", "deliverables", "revision_quota", "excluded_items", "initial_deadline", "contract_value", "summary"},
	}

	temp := float32(0.1)
	resp, err := s.client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), &genai.GenerateContentConfig{
		Temperature:      &temp,
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
	})
	if err != nil {
		return models.ExtractedScope{}, err
	}

	var out models.ExtractedScope
	if err := json.Unmarshal([]byte(resp.Text()), &out); err != nil {
		return models.ExtractedScope{}, err
	}
	if out.RevisionQuota < 0 {
		out.RevisionQuota = 2
	}
	if contractValue > 0 && out.ContractValue == 0 {
		out.ContractValue = contractValue
	}
	if len(out.Deliverables) == 0 {
		out.Deliverables = []string{"Hasil kerja utama sesuai brief"}
	}
	return out, nil
}

func extractScopeFallback(rawBrief string, hourlyRate, contractValue int64) models.ExtractedScope {
	lower := strings.ToLower(rawBrief)
	category := "Jasa Kreatif & Digital"
	switch {
	case strings.Contains(lower, "video") || strings.Contains(lower, "reels") || strings.Contains(lower, "editing"):
		category = "Video Editing"
	case strings.Contains(lower, "web") || strings.Contains(lower, "landing") || strings.Contains(lower, "aplikasi"):
		category = "Web Development"
	case strings.Contains(lower, "desain") || strings.Contains(lower, "feed") || strings.Contains(lower, "logo"):
		category = "Desain Grafis"
	}

	quota := 2
	reQuota := regexp.MustCompile(`(\d+)\s*x?\s*(?:kali\s*)?revisi`)
	if m := reQuota.FindStringSubmatch(lower); len(m) == 2 {
		if q, err := strconv.Atoi(m[1]); err == nil && q >= 0 && q <= 20 {
			quota = q
		}
	}

	if contractValue <= 0 {
		reJuta := regexp.MustCompile(`rp\s*([\d.,]+)\s*(jt|juta|rb|ribu)?`)
		if m := reJuta.FindStringSubmatch(lower); len(m) >= 2 {
			numStr := strings.ReplaceAll(strings.ReplaceAll(m[1], ".", ""), ",", ".")
			if f, err := strconv.ParseFloat(numStr, 64); err == nil {
				unit := ""
				if len(m) > 2 {
					unit = m[2]
				}
				switch unit {
				case "jt", "juta":
					contractValue = int64(f * 1_000_000)
				case "rb", "ribu":
					contractValue = int64(f * 1_000)
				default:
					contractValue = int64(f)
				}
			}
		}
		if contractValue <= 0 && hourlyRate > 0 {
			contractValue = hourlyRate * 10
		}
	}

	title := "Proyek " + category
	lines := strings.Split(strings.TrimSpace(rawBrief), "\n")
	if len(lines) > 0 && len(lines[0]) > 4 {
		first := strings.TrimSpace(lines[0])
		if len(first) > 64 {
			first = first[:61] + "..."
		}
		title = first
	}

	return models.ExtractedScope{
		Title:           title,
		Category:        category,
		Deliverables:    []string{"Output utama sesuai kesepakatan awal pada brief"},
		RevisionQuota:   quota,
		ExcludedItems:   []string{"Penambahan fitur/deliverable baru di luar brief", "Revisi setelah kuota habis"},
		InitialDeadline: time.Now().AddDate(0, 0, 5).Format("2006-01-02"),
		ContractValue:   contractValue,
		Summary:         fmt.Sprintf("Kesepakatan %s dengan batas %dx revisi.", category, quota),
	}
}

// --- Tool 2: classify_request ---

type ClassificationResult struct {
	Classification string `json:"classification"` // IN_SCOPE | GRAY_AREA | OUT_OF_SCOPE
	Confidence     int    `json:"confidence"`
	Reasoning      string `json:"reasoning"`
	MatchedClause  string `json:"matched_clause"`
	Source         string `json:"source"`
}

func (s *Service) ClassifyRequest(ctx context.Context, proj models.Project, history []models.ClientMessage, newMessage string) (ClassificationResult, error) {
	if s.client != nil {
		res, err := s.classifyWithGemini(ctx, proj, history, newMessage)
		if err == nil {
			res.Source = "gemini"
			return res, nil
		}
		log.Printf("gemini classify_request fallback: %v", err)
	}
	res := classifyFallback(proj, newMessage)
	res.Source = "heuristic_fallback"
	return res, nil
}

func (s *Service) classifyWithGemini(ctx context.Context, proj models.Project, history []models.ClientMessage, newMessage string) (ClassificationResult, error) {
	var histLines []string
	for _, m := range history {
		histLines = append(histLines, fmt.Sprintf("- [%s] %s", m.Sender, m.Content))
	}

	prompt := fmt.Sprintf(`Kamu adalah agen pelindung scope proyek freelancer Indonesia (Takar.in).
Analisislah pesan klien terbaru terhadap kesepakatan awal proyek:
- Judul: %s
- Brief awal: %s
- Deliverables: %v
- Pengecualian (Exclusions): %v
- Kuota revisi maksimal: %d
- Kuota revisi sudah terpakai: %d
- Histori chat sebelumnya:
%s

Pesan klien terbaru:
"%s"

Aturan klasifikasi ketat:
1. "OUT_OF_SCOPE": jika meminta deliverable baru, hal yang masuk daftar Exclusions, atau revisi saat revisions_used >= revision_quota.
2. "GRAY_AREA": jika permintaan ambigu/kurang jelas apakah masih perbaikan minor atau tambahan pekerjaan baru.
3. "IN_SCOPE": jika masih termasuk revisi minor dalam deliverables dan revisions_used < revision_quota.

Berikan reasoning singkat dalam Bahasa Indonesia yang merujuk ke poin kesepakatan (clause traceability).`,
		proj.Title, proj.RawBrief, proj.Deliverables, proj.ExcludedItems,
		proj.RevisionQuota, proj.RevisionsUsed, strings.Join(histLines, "\n"), newMessage,
	)

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"classification": {
				Type: genai.TypeString,
				Enum: []string{models.ClassInScope, models.ClassGrayArea, models.ClassOutOfScope},
			},
			"confidence":     {Type: genai.TypeInteger},
			"reasoning":      {Type: genai.TypeString},
			"matched_clause": {Type: genai.TypeString},
		},
		Required: []string{"classification", "confidence", "reasoning", "matched_clause"},
	}

	temp := float32(0.1)
	resp, err := s.client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), &genai.GenerateContentConfig{
		Temperature:      &temp,
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
	})
	if err != nil {
		return ClassificationResult{}, err
	}

	var out ClassificationResult
	if err := json.Unmarshal([]byte(resp.Text()), &out); err != nil {
		return ClassificationResult{}, err
	}
	if out.Confidence <= 0 || out.Confidence > 100 {
		out.Confidence = 90
	}
	return out, nil
}

func classifyFallback(proj models.Project, msg string) ClassificationResult {
	lower := strings.ToLower(msg)
	outKeywords := []string{"tambah", "sekalian", "vertical", "vertikal", "reels", "tiktok", "scene", "admin", "login", "payment", "ubah konsep", "total", "halaman baru", "cetak", "syuting ulang"}
	grayKeywords := []string{"mungkin", "gimana kalau", "bisa sekalian", "opsi lain", "coba lihat", "agak beda"}

	for _, kw := range outKeywords {
		if strings.Contains(lower, kw) {
			return ClassificationResult{
				Classification: models.ClassOutOfScope,
				Confidence:     93,
				Reasoning:      fmt.Sprintf("Permintaan mengandung item tambahan ('%s') di luar kesepakatan awal atau melewati kuota %dx revisi.", kw, proj.RevisionQuota),
				MatchedClause:  fmt.Sprintf("Exclusions & batas %dx revisi (%d/%d terpakai)", proj.RevisionQuota, proj.RevisionsUsed, proj.RevisionQuota),
			}
		}
	}

	if proj.RevisionsUsed >= proj.RevisionQuota {
		return ClassificationResult{
			Classification: models.ClassOutOfScope,
			Confidence:     92,
			Reasoning:      fmt.Sprintf("Kuota revisi awal (%d/%d) sudah habis terpakai.", proj.RevisionsUsed, proj.RevisionQuota),
			MatchedClause:  fmt.Sprintf("Batas kuota %dx revisi", proj.RevisionQuota),
		}
	}

	for _, kw := range grayKeywords {
		if strings.Contains(lower, kw) {
			return ClassificationResult{
				Classification: models.ClassGrayArea,
				Confidence:     76,
				Reasoning:      "Permintaan berpotensi menambah beban kerja namun detail cakupannya perlu diklarifikasi dulu dengan klien.",
				MatchedClause:  "Klarifikasi lingkup deliverables",
			}
		}
	}

	return ClassificationResult{
		Classification: models.ClassInScope,
		Confidence:     89,
		Reasoning:      fmt.Sprintf("Permintaan masih berupa penyesuaian minor dalam scope dan kuota revisi masih tersedia (%d/%d).", proj.RevisionsUsed+1, proj.RevisionQuota),
		MatchedClause:  fmt.Sprintf("Kuota revisi (%d/%d)", proj.RevisionsUsed, proj.RevisionQuota),
	}
}

// --- Tool 3: estimate_cost ---

type EstimateWorkResult struct {
	Summary        string   `json:"summary"`
	ComplexityTier string   `json:"complexity_tier"` // minor | moderate | major
	EstimatedHours float64  `json:"estimated_hours"`
	Breakdown      []string `json:"cost_breakdown"`
	RecommendedFee int64    `json:"recommended_fee"`
	FeeFormula     string   `json:"fee_formula"`
	Source         string   `json:"source"`
}

func (s *Service) EstimateWork(ctx context.Context, proj models.Project, newMessage string) (EstimateWorkResult, error) {
	var res EstimateWorkResult
	if s.client != nil {
		aiRes, err := s.estimateWithGemini(ctx, proj, newMessage)
		if err == nil {
			res = aiRes
			res.Source = "gemini"
		} else {
			log.Printf("gemini estimate_cost fallback: %v", err)
		}
	}
	if res.Summary == "" {
		res = estimateFallback(newMessage)
		res.Source = "heuristic_fallback"
	}

	res.ComplexityTier = normalizeTier(res.ComplexityTier)
	if res.EstimatedHours <= 0 {
		res.EstimatedHours = 3
	}
	fee, formula := CalculateFee(
		proj.ContractValue,
		proj.PricingMode,
		proj.RateRules,
		proj.HourlyRate,
		res.ComplexityTier,
		res.EstimatedHours,
	)
	res.RecommendedFee = fee
	res.FeeFormula = formula
	return res, nil
}

func (s *Service) estimateWithGemini(ctx context.Context, proj models.Project, newMessage string) (EstimateWorkResult, error) {
	prompt := fmt.Sprintf(`Kamu adalah estimator pekerjaan freelancer digital Indonesia.
Hitung bobot perubahan dan perkiraan jam kerja untuk permintaan tambahan berikut (JANGAN hitung rupiah, cukup bobot dan jam kerja):
- Proyek: %s (%s)
- Permintaan klien: "%s"

Pilih complexity_tier:
- "minor": perubahan kecil (~1-2 jam)
- "moderate": tambahan fitur/scene/adaptasi format (~3-5 jam)
- "major": perombakan total / modul besar (~6-16 jam)

Tulis summary singkat (maks 12 kata) dan cost_breakdown berisi rincian langkah kerja dalam Bahasa Indonesia.`,
		proj.Title, proj.Category, newMessage,
	)

	schema := &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"summary":         {Type: genai.TypeString},
			"complexity_tier": {Type: genai.TypeString, Enum: []string{models.TierMinor, models.TierModerate, models.TierMajor}},
			"estimated_hours": {Type: genai.TypeNumber},
			"cost_breakdown":  {Type: genai.TypeArray, Items: &genai.Schema{Type: genai.TypeString}},
		},
		Required: []string{"summary", "complexity_tier", "estimated_hours", "cost_breakdown"},
	}

	temp := float32(0.1)
	resp, err := s.client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), &genai.GenerateContentConfig{
		Temperature:      &temp,
		ResponseMIMEType: "application/json",
		ResponseSchema:   schema,
	})
	if err != nil {
		return EstimateWorkResult{}, err
	}

	var out EstimateWorkResult
	if err := json.Unmarshal([]byte(resp.Text()), &out); err != nil {
		return EstimateWorkResult{}, err
	}
	return out, nil
}

func estimateFallback(msg string) EstimateWorkResult {
	lower := strings.ToLower(msg)
	tier := models.TierModerate
	hours := 4.0
	breakdown := []string{"Persiapan aset & penyesuaian struktur kerja (2 jam)", "Eksekusi tambahan permintaan & quality check (2 jam)"}

	if strings.Contains(lower, "total") || strings.Contains(lower, "admin") || strings.Contains(lower, "login") || strings.Contains(lower, "ulang") {
		tier = models.TierMajor
		hours = 8.0
		breakdown = []string{"Perancangan modul/konsep baru (3 jam)", "Implementasi inti & integrasi (4 jam)", "Pengujian akhir (1 jam)"}
	} else if strings.Contains(lower, "warna") || strings.Contains(lower, "teks") || strings.Contains(lower, "font") {
		tier = models.TierMinor
		hours = 1.5
		breakdown = []string{"Penyesuaian detail & ekspor ulang file final (1.5 jam)"}
	}

	summary := strings.TrimSpace(msg)
	if len(summary) > 72 {
		summary = summary[:69] + "..."
	}
	return EstimateWorkResult{
		Summary:        summary,
		ComplexityTier: tier,
		EstimatedHours: hours,
		Breakdown:      breakdown,
	}
}

// --- Tool 6 & 7 Helpers: Approval Link, WhatsApp URL & Reminders ---

func GenerateToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func BuildDocumentNumber(changeOrderID int64, now time.Time) string {
	return fmt.Sprintf("CO-%d-%03d", now.Year(), changeOrderID)
}

func BuildWhatsAppURL(clientPhone, draftedMessage, approvalURL string) string {
	phone := normalizeDigits(clientPhone)
	text := strings.TrimSpace(draftedMessage)
	if approvalURL != "" && !strings.Contains(text, approvalURL) {
		text = text + "\n\nLink persetujuan Change Order:\n" + approvalURL
	}
	q := url.QueryEscape(text)
	if phone == "" {
		return "https://wa.me/?text=" + q
	}
	return "https://wa.me/" + phone + "?text=" + q
}

func BuildReminders(changeOrderID int64, proj models.Project, fee int64, docNumber, approvalURL string, now time.Time) []models.Reminder {
	feeStr := FormatIDR(fee)
	return []models.Reminder{
		{
			ChangeOrderID: changeOrderID,
			ScheduledFor:  now.AddDate(0, 0, 1),
			DraftMessage:  fmt.Sprintf("Halo %s, izin mengingatkan kembali untuk persetujuan/pembayaran Change Order %s (%s) proyek %s ya. Link: %s", proj.ClientName, docNumber, feeStr, proj.Title, approvalURL),
			Status:        "scheduled",
		},
		{
			ChangeOrderID: changeOrderID,
			ScheduledFor:  now.AddDate(0, 0, 3),
			DraftMessage:  fmt.Sprintf("Halo %s, follow up H+3 untuk dokumen %s (%s) agar pengerjaan tambahan %s bisa tetap sesuai jadwal. Terima kasih!", proj.ClientName, docNumber, feeStr, proj.Title),
			Status:        "scheduled",
		},
		{
			ChangeOrderID: changeOrderID,
			ScheduledFor:  now.AddDate(0, 0, 7),
			DraftMessage:  fmt.Sprintf("Halo %s, pengingat H+7 untuk penyelesaian Change Order %s (%s) proyek %s. Mohon konfirmasinya jika sudah diproses ya. Terima kasih!", proj.ClientName, docNumber, feeStr, proj.Title),
			Status:        "scheduled",
		},
	}
}

func normalizeDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	out := b.String()
	if strings.HasPrefix(out, "0") {
		out = "62" + out[1:]
	}
	return out
}
