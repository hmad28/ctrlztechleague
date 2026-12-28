package agent

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"google.golang.org/genai"
)

type Service struct {
	apiKey  string
	model   string
	limiter *RateLimiter
}

func NewService(apiKey, model string) *Service {
	return NewServiceWithLimits(apiKey, model, 10, 200, 5)
}

func NewServiceWithLimits(apiKey, model string, globalRPM, globalRPD, perIPRPM int) *Service {
	if model == "" {
		model = "gemini-3.5-flash-lite"
	}
	return &Service{
		apiKey:  apiKey,
		model:   model,
		limiter: NewRateLimiter(globalRPM, globalRPD, perIPRPM),
	}
}

func (s *Service) HasGemini() bool {
	return strings.TrimSpace(s.apiKey) != ""
}

func (s *Service) QuotaStats() RateLimitStats {
	if s.limiter == nil {
		return RateLimitStats{}
	}
	return s.limiter.Stats()
}

// ExtractScope implements Tool 1: extract_scope
func (s *Service) ExtractScope(ctx context.Context, rawBrief string, contractValue int64, category string) models.ScopeExtractionResult {
	if s.HasGemini() && s.limiter.Allow(clientIPFromContext(ctx)) {
		if res, err := s.extractScopeGemini(ctx, rawBrief, contractValue, category); err == nil {
			res.Source = "gemini"
			return res
		}
	}
	return extractScopeDeterministic(rawBrief, contractValue, category)
}

func (s *Service) extractScopeGemini(ctx context.Context, rawBrief string, contractValue int64, category string) (models.ScopeExtractionResult, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  s.apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return models.ScopeExtractionResult{}, err
	}
	prompt := fmt.Sprintf(`Kamu adalah asisten AI Takar.in (Scope Guardian untuk freelancer Indonesia).
Ekstrak scope proyek dari brief berikut dalam format JSON murni tanpa markdown:
{
  "deliverables": ["item1", "item2"],
  "exclusions": ["hal di luar scope 1", "hal di luar scope 2"],
  "revision_quota": 2,
  "initial_deadline": "YYYY-MM-DD",
  "suggested_value": 3000000,
  "summary": "Ringkasan 1 kalimat"
}
Kategori jasa: %s
Nilai kontrak hint: %d
Brief klien:
%s`, category, contractValue, rawBrief)

	resp, err := client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return models.ScopeExtractionResult{}, err
	}
	var out models.ScopeExtractionResult
	if err := json.Unmarshal([]byte(cleanJSON(resp.Text())), &out); err != nil {
		return models.ScopeExtractionResult{}, err
	}
	if len(out.Deliverables) == 0 {
		return models.ScopeExtractionResult{}, fmt.Errorf("empty deliverables")
	}
	if out.RevisionQuota <= 0 {
		out.RevisionQuota = 2
	}
	if out.SuggestedValue <= 0 {
		out.SuggestedValue = contractValue
	}
	return out, nil
}

func extractScopeDeterministic(rawBrief string, contractValue int64, category string) models.ScopeExtractionResult {
	lower := strings.ToLower(rawBrief)
	quota := 2
	if m := regexp.MustCompile(`(\d+)\s*x\s*revisi`).FindStringSubmatch(lower); len(m) == 2 {
		if q, err := strconv.Atoi(m[1]); err == nil && q > 0 {
			quota = q
		}
	}

	deliverables := []string{}
	exclusions := []string{}

	// Split out "di luar scope" clause if present
	parts := regexp.MustCompile(`(?i)di\s*luar\s*scope\s*:?|luar\s*scope\s*:?|exclude\s*:?`).Split(rawBrief, 2)
	inPart := parts[0]
	for _, chunk := range strings.FieldsFunc(inPart, func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
		c := strings.TrimSpace(chunk)
		c = regexp.MustCompile(`(?i)^(deal\s+rp[\d.,jt]+\s*(untuk)?|untuk|termasuk|maks(imal)?\s*\d+x\s*revisi.*)$`).ReplaceAllString(c, "")
		c = strings.TrimSpace(strings.Trim(c, "."))
		if len(c) >= 4 && len(c) <= 64 && !strings.Contains(strings.ToLower(c), "revisi") {
			deliverables = append(deliverables, titleFirst(c))
		}
	}
	if len(parts) == 2 {
		for _, chunk := range strings.FieldsFunc(parts[1], func(r rune) bool { return r == ',' || r == ';' || r == '\n' }) {
			c := strings.TrimSpace(strings.Trim(chunk, "."))
			if len(c) >= 3 && len(c) <= 64 {
				exclusions = append(exclusions, titleFirst(c))
			}
		}
	}

	if len(deliverables) == 0 {
		switch {
		case strings.Contains(strings.ToLower(category), "video"):
			deliverables = []string{"Video Compro 60s (16:9)", "Color Grading & Mixing", "Musik Bebas Royalti"}
		case strings.Contains(strings.ToLower(category), "web"):
			deliverables = []string{"Landing Page 5 Section", "Responsif Mobile & Desktop", "Form Kontak Email"}
		default:
			deliverables = []string{"3 Konsep Desain Utama", "2 Putaran Revisi Minor", "Export High-Res"}
		}
	}
	if len(exclusions) == 0 {
		switch {
		case strings.Contains(strings.ToLower(category), "video"):
			exclusions = []string{"Penambahan scene baru", "Format vertikal Reels/TikTok", "Voice over tambahan"}
		case strings.Contains(strings.ToLower(category), "web"):
			exclusions = []string{"Halaman admin dashboard", "Sistem login & register", "Payment gateway"}
		default:
			exclusions = []string{"Perubahan konsep total", "File cetak ukuran besar", "Penambahan aset ilustrasi baru"}
		}
	}

	val := contractValue
	if val <= 0 {
		val = 3000000
	}
	return models.ScopeExtractionResult{
		Deliverables:    deliverables,
		Exclusions:      exclusions,
		RevisionQuota:   quota,
		InitialDeadline: "2026-12-28",
		SuggestedValue:  val,
		Summary:         fmt.Sprintf("%d deliverable terkunci, kuota maksimal %dx revisi minor.", len(deliverables), quota),
		Source:          "deterministic",
	}
}

type ClassificationResult struct {
	Classification string  `json:"classification"` // IN_SCOPE | GRAY_AREA | OUT_OF_SCOPE
	Confidence     float64 `json:"confidence"`
	Reasoning      string  `json:"reasoning"`
	MatchedClause  string  `json:"matched_clause"`
	ComplexityTier string  `json:"complexity_tier"` // minor | moderate | major
	EstimatedHours float64 `json:"estimated_hours"`
	Summary        string  `json:"summary"`
	Source         string  `json:"source"`
}

// ClassifyAndEstimate implements Tools 2 & 3 analysis via Gemini (with deterministic fallback).
func (s *Service) ClassifyAndEstimate(ctx context.Context, project models.Project, clientMessage string) ClassificationResult {
	if s.HasGemini() && s.limiter.Allow(clientIPFromContext(ctx)) {
		if res, err := s.classifyGemini(ctx, project, clientMessage); err == nil {
			res.Source = "gemini"
			return res
		}
	}
	return classifyDeterministic(project, clientMessage)
}

func (s *Service) classifyGemini(ctx context.Context, project models.Project, clientMessage string) (ClassificationResult, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  s.apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return ClassificationResult{}, err
	}
	prompt := fmt.Sprintf(`Kamu adalah Agen AI Takar.in (Scope Guardian).
Analisis pesan klien berikut terhadap scope proyek dan jawab JSON murni tanpa markdown:
{
  "classification": "IN_SCOPE" | "GRAY_AREA" | "OUT_OF_SCOPE",
  "confidence": 0.94,
  "reasoning": "Alasan singkat dalam Bahasa Indonesia merujuk klausul scope",
  "matched_clause": "Klausul yang terpicu",
  "complexity_tier": "minor" | "moderate" | "major",
  "estimated_hours": 4.0,
  "summary": "Ringkasan 1 kalimat permintaan tambahan untuk Change Order"
}
JANGAN menghitung nominal rupiah; cukup tentukan complexity_tier dan estimated_hours.

Proyek: %s (%s)
Deliverables: %v
Exclusions: %v
Kuota revisi: %d / %d terpakai
Pesan klien: "%s"`,
		project.Title, project.Category, project.Deliverables, project.Exclusions,
		project.RevisionsUsed, project.RevisionQuota, clientMessage)

	resp, err := client.Models.GenerateContent(ctx, s.model, genai.Text(prompt), &genai.GenerateContentConfig{
		ResponseMIMEType: "application/json",
	})
	if err != nil {
		return ClassificationResult{}, err
	}
	var out ClassificationResult
	if err := json.Unmarshal([]byte(cleanJSON(resp.Text())), &out); err != nil {
		return ClassificationResult{}, err
	}
	if out.Classification != "IN_SCOPE" && out.Classification != "GRAY_AREA" && out.Classification != "OUT_OF_SCOPE" {
		return ClassificationResult{}, fmt.Errorf("invalid classification")
	}
	if out.ComplexityTier != "minor" && out.ComplexityTier != "moderate" && out.ComplexityTier != "major" {
		out.ComplexityTier = "moderate"
	}
	if out.EstimatedHours <= 0 {
		out.EstimatedHours = 4
	}
	if out.Confidence <= 0 || out.Confidence > 1 {
		out.Confidence = 0.88
	}
	return out, nil
}

func classifyDeterministic(project models.Project, msg string) ClassificationResult {
	lower := strings.ToLower(msg)
	outKeywords := []string{"reels", "tiktok", "scene baru", "syuting ulang", "admin", "login", "register", "payment", "cetak", "voice over", "halaman baru", "sekalian tambah", "fitur baru", "ubah konsep total", "ganti total", "dashboard", "mobile app"}
	grayKeywords := []string{"konsep", "agak beda", "geser gaya", "mungkin", "kurang sreg", "ganti nuansa", "ubah arah", "revisi lagi", "bisa sekalian"}
	inKeywords := []string{"typo", "warna", "cerah", "gelap dikit", "font", "spasi", "kecil", "minor", "copywriting", "judul", "geser posisi", "subtitle"}

	// Check explicit exclusion match first
	for _, ex := range project.Exclusions {
		for _, tok := range strings.Fields(strings.ToLower(ex)) {
			if len(tok) >= 5 && strings.Contains(lower, tok) {
				tier := "moderate"
				hours := 4.0
				if strings.Contains(lower, "admin") || strings.Contains(lower, "login") || strings.Contains(lower, "syuting") || strings.Contains(lower, "total") {
					tier = "major"
					hours = 8.0
				}
				return ClassificationResult{
					Classification: "OUT_OF_SCOPE",
					Confidence:     0.94,
					Reasoning:      fmt.Sprintf("Melanggar daftar exclusions: \"%s\" (kuota revisi %d/%d).", ex, project.RevisionsUsed, project.RevisionQuota),
					MatchedClause:  "Exclusion: " + ex,
					ComplexityTier: tier,
					EstimatedHours: hours,
					Summary:        cleanSummary(msg),
					Source:         "deterministic",
				}
			}
		}
	}

	for _, kw := range outKeywords {
		if strings.Contains(lower, kw) {
			tier := "moderate"
			hours := 4.0
			if strings.Contains(lower, "admin") || strings.Contains(lower, "login") || strings.Contains(lower, "syuting") || strings.Contains(lower, "payment") {
				tier = "major"
				hours = 8.0
			}
			return ClassificationResult{
				Classification: "OUT_OF_SCOPE",
				Confidence:     0.92,
				Reasoning:      fmt.Sprintf("Terdeteksi permintaan tambahan di luar brief awal (kata kunci \"%s\", kuota revisi %d/%d).", kw, project.RevisionsUsed, project.RevisionQuota),
				MatchedClause:  fmt.Sprintf("Di luar deliverables awal (%s)", kw),
				ComplexityTier: tier,
				EstimatedHours: hours,
				Summary:        cleanSummary(msg),
				Source:         "deterministic",
			}
		}
	}

	for _, kw := range grayKeywords {
		if strings.Contains(lower, kw) {
			return ClassificationResult{
				Classification: "GRAY_AREA",
				Confidence:     0.78,
				Reasoning:      fmt.Sprintf("Permintaan ambigu (\"%s\") — perlu konfirmasi apakah termasuk revisi minor atau perubahan arah baru.", kw),
				MatchedClause:  "Batas revisi minor vs ubah arah",
				ComplexityTier: "moderate",
				EstimatedHours: 3.0,
				Summary:        cleanSummary(msg),
				Source:         "deterministic",
			}
		}
	}

	if project.RevisionsUsed >= project.RevisionQuota {
		return ClassificationResult{
			Classification: "OUT_OF_SCOPE",
			Confidence:     0.89,
			Reasoning:      fmt.Sprintf("Kuota revisi minor sudah habis (%d/%d terpakai). Permintaan tambahan otomatis masuk antrean Change Order.", project.RevisionsUsed, project.RevisionQuota),
			MatchedClause:  fmt.Sprintf("Batas kuota %dx revisi terlampaui", project.RevisionQuota),
			ComplexityTier: "minor",
			EstimatedHours: 2.0,
			Summary:        cleanSummary(msg),
			Source:         "deterministic",
		}
	}

	for _, kw := range inKeywords {
		if strings.Contains(lower, kw) {
			return ClassificationResult{
				Classification: "IN_SCOPE",
				Confidence:     0.95,
				Reasoning:      fmt.Sprintf("Termasuk revisi minor dalam kesepakatan awal (kuota akan menjadi %d/%d).", project.RevisionsUsed+1, project.RevisionQuota),
				MatchedClause:  "Revisi minor dalam kuota",
				ComplexityTier: "minor",
				EstimatedHours: 0.5,
				Summary:        cleanSummary(msg),
				Source:         "deterministic",
			}
		}
	}

	return ClassificationResult{
		Classification: "IN_SCOPE",
		Confidence:     0.85,
		Reasoning:      fmt.Sprintf("Masih selaras dengan deliverables proyek dan kuota revisi tersisa (%d/%d).", project.RevisionsUsed, project.RevisionQuota),
		MatchedClause:  "Dalam lingkup brief awal",
		ComplexityTier: "minor",
		EstimatedHours: 1.0,
		Summary:        cleanSummary(msg),
		Source:         "deterministic",
	}
}

// DraftMessage returns a polite Indonesian message according to chosen tone.
func DraftMessage(tone string, clientName, summary string, fee int64, proposedDeadline string, approvalURL string) string {
	feeStr := store.FormatRupiah(fee)
	dlStr := store.FormatDateIDShort(proposedDeadline)
	linkLine := ""
	if approvalURL != "" {
		linkLine = "\n\nDetail & tombol persetujuan: " + approvalURL
	}
	switch tone {
	case "neutral":
		return fmt.Sprintf("Halo %s, menindaklanjuti permintaan tambahan (%s), item tersebut berada di luar scope kesepakatan awal. Estimasi biaya tambahan sebesar %s dengan penyesuaian deadline ke %s.%s", clientName, summary, feeStr, dlStr, linkLine)
	case "firm":
		return fmt.Sprintf("Halo %s, sesuai kesepakatan awal kami, permintaan \"%s\" masuk kategori pekerjaan tambahan (Change Order) di luar kontrak. Biaya tambahan %s dan deadline baru %s perlu disetujui sebelum pengerjaan dimulai.%s", clientName, summary, feeStr, dlStr, linkLine)
	default: // warm
		return fmt.Sprintf("Halo %s, terima kasih masukannya! Untuk tambahan \"%s\" ini di luar scope/kuota revisi awal ya. Biar tetap rapi & enak, estimasinya %s dengan target selesai %s.%s", clientName, summary, feeStr, dlStr, linkLine)
	}
}

func DraftWaivedMessage(clientName, summary string) string {
	return fmt.Sprintf("Halo %s, khusus untuk \"%s\" kali ini saya bantu gratiskan sebagai bonus menjaga kerja sama kita ya. Untuk tambahan di luar scope berikutnya akan kita catat melalui Change Order agar jadwal tetap terkendali.", clientName, summary)
}

func DraftClarifyMessage(clientName, summary string) string {
	return fmt.Sprintf("Halo %s, boleh bantu pastikan sedikit detail terkait \"%s\"? Apakah ini revisi minor pada aset yang sudah ada, atau butuh konsep/output baru? Supaya saya bisa pastikan apakah masuk kuota atau perlu estimasi tambahan.", clientName, summary)
}

// GenerateApprovalToken creates an unguessable approval token for /approve/:token.
func GenerateApprovalToken() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return "tk_" + hex.EncodeToString(b)
}

// BuildReminders implements Tool 7: schedule_reminder (H+1, H+3, H+7).
func BuildReminders(docNumber, clientName, proposedDeadline string, fee int64) []models.Reminder {
	now := time.Now()
	feeStr := store.FormatRupiah(fee)
	dlStr := store.FormatDateIDShort(proposedDeadline)
	return []models.Reminder{
		{
			Label:        "H+1",
			ScheduledFor: now.Add(24 * time.Hour),
			DraftMessage: fmt.Sprintf("Halo %s, sekadar follow-up tautan persetujuan Change Order %s (%s) ya.", clientName, docNumber, feeStr),
			Status:       "scheduled",
		},
		{
			Label:        "H+3",
			ScheduledFor: now.Add(72 * time.Hour),
			DraftMessage: fmt.Sprintf("Pengingat deadline %s & DP 50%% untuk Change Order %s.", dlStr, docNumber),
			Status:       "scheduled",
		},
		{
			Label:        "H+7",
			ScheduledFor: now.Add(168 * time.Hour),
			DraftMessage: fmt.Sprintf("Konfirmasi final pembayaran & arsip dokumen %s.", docNumber),
			Status:       "scheduled",
		},
	}
}

func cleanJSON(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}

func cleanSummary(msg string) string {
	s := strings.TrimSpace(strings.Trim(msg, "\"'"))
	if len(s) > 120 {
		s = s[:117] + "..."
	}
	return s
}

func titleFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
