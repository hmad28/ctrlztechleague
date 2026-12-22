package httpapi

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	ledongpdf "github.com/ledongthuc/pdf"
)

func (s *Server) listProjects(c fiber.Ctx) error {
	items, metrics, err := s.store.ListProjects(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"projects": items,
		"metrics":  metrics,
	})
}

type extractScopeRequest struct {
	RawBrief       string           `json:"raw_brief"`
	HourlyRate     int64            `json:"hourly_rate"`
	ContractValue  int64            `json:"contract_value"`
	Save           bool             `json:"save"`
	RateCardID     *int64           `json:"rate_card_id"`
	Title          string           `json:"title"`
	ClientName     string           `json:"client_name"`
	ClientWhatsApp string           `json:"client_whatsapp"`
	PricingMode    string           `json:"pricing_mode"`
	RateRules      models.RateRules `json:"rate_rules"`
}

func (s *Server) extractScope(c fiber.Ctx) error {
	var body extractScopeRequest
	ct := strings.ToLower(c.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		parsed, err := parseExtractScopeMultipart(c)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		body = parsed
	} else {
		if err := c.Bind().Body(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload extract-scope tidak valid"})
		}
	}
	if strings.TrimSpace(body.RawBrief) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "raw_brief atau brief_file wajib diisi"})
	}

	start := time.Now()
	res, err := s.agent.ExtractScope(c.Context(), body.RawBrief, body.HourlyRate, body.ContractValue)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	dur := int(time.Since(start).Milliseconds())

	if !body.Save || s.store == nil {
		return c.JSON(fiber.Map{
			"scope":       res.Scope,
			"source":      res.Source,
			"duration_ms": dur,
		})
	}

	proj, err := s.saveNewProject(c.Context(), createProjectPayload{
		RateCardID:      body.RateCardID,
		Title:           fallbackStr(body.Title, res.Scope.Title),
		ClientName:      fallbackStr(body.ClientName, "Klien Baru"),
		ClientWhatsApp:  body.ClientWhatsApp,
		Category:        res.Scope.Category,
		RawBrief:        body.RawBrief,
		Deliverables:    res.Scope.Deliverables,
		ExcludedItems:   res.Scope.ExcludedItems,
		RevisionQuota:   res.Scope.RevisionQuota,
		PricingMode:     body.PricingMode,
		RateRules:       body.RateRules,
		HourlyRate:      body.HourlyRate,
		InitialDeadline: &res.Scope.InitialDeadline,
		ContractValue:   res.Scope.ContractValue,
	}, dur, res.Source)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"scope":   res.Scope,
		"source":  res.Source,
		"project": proj,
	})
}

type createProjectPayload struct {
	RateCardID      *int64           `json:"rate_card_id"`
	Title           string           `json:"title"`
	ClientName      string           `json:"client_name"`
	ClientWhatsApp  string           `json:"client_whatsapp"`
	Category        string           `json:"category"`
	RawBrief        string           `json:"raw_brief"`
	Deliverables    []string         `json:"deliverables"`
	ExcludedItems   []string         `json:"excluded_items"`
	RevisionQuota   int              `json:"revision_quota"`
	PricingMode     string           `json:"pricing_mode"`
	RateRules       models.RateRules `json:"rate_rules"`
	HourlyRate      int64            `json:"hourly_rate"`
	InitialDeadline *string          `json:"initial_deadline"`
	ContractValue   int64            `json:"contract_value"`
}

func (s *Server) createProject(c fiber.Ctx) error {
	var body createProjectPayload
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload proyek tidak valid"})
	}
	if strings.TrimSpace(body.Title) == "" || strings.TrimSpace(body.ClientName) == "" || strings.TrimSpace(body.RawBrief) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "title, client_name, dan raw_brief wajib diisi"})
	}
	proj, err := s.saveNewProject(c.Context(), body, 0, "human_verified")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(proj)
}

func (s *Server) saveNewProject(ctx context.Context, body createProjectPayload, extractMS int, source string) (models.Project, error) {
	pricingMode := body.PricingMode
	rules := body.RateRules
	hourly := body.HourlyRate
	category := body.Category

	if body.RateCardID != nil {
		if rc, err := s.store.GetRateCard(ctx, *body.RateCardID); err == nil {
			if pricingMode == "" {
				pricingMode = rc.PricingMode
			}
			if rules == (models.RateRules{}) {
				rules = rc.Rules
			}
			if hourly == 0 && rc.Rules.HourlyRate > 0 {
				hourly = rc.Rules.HourlyRate
			}
			if category == "" {
				category = rc.ServiceName
			}
		}
	}
	if pricingMode == "" {
		pricingMode = models.PricingComplexityPercent
	}
	if rules == (models.RateRules{}) {
		rules = models.RateRules{MinorPct: 10, ModeratePct: 20, MajorPct: 40, HourlyRate: maxInt64(hourly, 150000)}
	}
	if hourly <= 0 {
		hourly = maxInt64(rules.HourlyRate, 150000)
	}

	proj, err := s.store.CreateProject(ctx, models.Project{
		RateCardID:      body.RateCardID,
		Title:           strings.TrimSpace(body.Title),
		ClientName:      strings.TrimSpace(body.ClientName),
		ClientWhatsApp:  strings.TrimSpace(body.ClientWhatsApp),
		Category:        strings.TrimSpace(category),
		RawBrief:        strings.TrimSpace(body.RawBrief),
		Deliverables:    body.Deliverables,
		ExcludedItems:   body.ExcludedItems,
		RevisionQuota:   body.RevisionQuota,
		PricingMode:     pricingMode,
		RateRules:       rules,
		HourlyRate:      hourly,
		InitialDeadline: body.InitialDeadline,
		ContractValue:   body.ContractValue,
		Status:          "active",
	})
	if err != nil {
		return models.Project{}, err
	}

	_, _ = s.store.CreateAgentTrace(ctx, proj.ID, nil, 1, "extract_scope",
		map[string]any{"brief_length": len(proj.RawBrief), "contract_value": proj.ContractValue},
		map[string]any{"deliverables": proj.Deliverables, "revision_quota": proj.RevisionQuota, "excluded_items": proj.ExcludedItems, "source": source},
		"DONE", extractMS,
	)
	return proj, nil
}

func (s *Server) getProjectWorkspace(c fiber.Ctx) error {
	proj, err := s.store.GetProjectByIDOrSlug(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	msgs, err := s.store.ListMessages(c.Context(), proj.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	traces, err := s.store.ListAgentTraces(c.Context(), proj.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	orders, err := s.store.ListChangeOrdersByProject(c.Context(), proj.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	reminders, err := s.store.ListRemindersByProject(c.Context(), proj.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	for i := range orders {
		s.enrichChangeOrder(&orders[i], proj)
	}

	var drafts map[string]string
	for _, co := range orders {
		if co.GateDecision == models.DecisionPending {
			dl := ""
			if co.ProposedDeadline != nil {
				dl = *co.ProposedDeadline
			}
			drafts = agent.DraftMessagesByTone(proj, co.Summary, co.AdditionalFee, dl, models.ClassOutOfScope)
			break
		}
	}

	return c.JSON(fiber.Map{
		"project":        proj,
		"messages":       msgs,
		"agent_traces":   traces,
		"change_orders":  orders,
		"reminders":      reminders,
		"drafts_by_tone": drafts,
	})
}

func (s *Server) updateProjectSettings(c fiber.Ctx) error {
	proj, err := s.store.GetProjectByIDOrSlug(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	var body struct {
		ClientWhatsApp *string           `json:"client_whatsapp"`
		RevisionQuota  *int              `json:"revision_quota"`
		PricingMode    *string           `json:"pricing_mode"`
		RateRules      *models.RateRules `json:"rate_rules"`
		HourlyRate     *int64            `json:"hourly_rate"`
		Deliverables   []string          `json:"deliverables"`
		ExcludedItems  []string          `json:"excluded_items"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload pengaturan tidak valid"})
	}
	updated, err := s.store.UpdateProjectSettings(
		c.Context(), proj.ID, body.ClientWhatsApp, body.RevisionQuota,
		body.PricingMode, body.RateRules, body.HourlyRate, body.Deliverables, body.ExcludedItems,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (s *Server) deleteProject(c fiber.Ctx) error {
	id, err := s.store.DeleteProject(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		if errors.Is(err, store.ErrDemoProtected) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"deleted": true, "id": id})
}

func (s *Server) resetDemoProject(c fiber.Ctx) error {
	proj, err := s.store.GetProjectByIDOrSlug(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	reset, err := s.store.ResetDemoProject(c.Context(), proj.ID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	msgs, _ := s.store.ListMessages(c.Context(), reset.ID)
	return c.JSON(fiber.Map{
		"project":       reset,
		"messages":      msgs,
		"agent_traces":  []models.AgentTrace{},
		"change_orders": []models.ChangeOrder{},
		"reminders":     []models.Reminder{},
	})
}

func (s *Server) postProjectMessage(c fiber.Ctx) error {
	proj, err := s.store.GetProjectByIDOrSlug(c.Context(), c.Params("id"))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	var body struct {
		Sender  string `json:"sender"`
		Channel string `json:"channel"`
		Content string `json:"content"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload pesan tidak valid"})
	}
	body.Content = strings.TrimSpace(body.Content)
	if body.Content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "content pesan wajib diisi"})
	}
	if body.Sender == "" {
		body.Sender = "client"
	}
	if body.Channel == "" {
		body.Channel = "web_demo"
	}

	res, err := s.runMessagePipeline(c.Context(), proj, body.Sender, body.Channel, body.Content, nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

type messagePipelineResult struct {
	Message      models.ClientMessage `json:"message"`
	Project      models.Project       `json:"project"`
	AgentTraces  []models.AgentTrace  `json:"agent_traces,omitempty"`
	ChangeOrder  *models.ChangeOrder  `json:"change_order"`
	DraftsByTone map[string]string    `json:"drafts_by_tone,omitempty"`
}

func (s *Server) runMessagePipeline(ctx context.Context, proj models.Project, sender, channel, content string, externalID *string) (messagePipelineResult, error) {
	history, _ := s.store.ListMessages(ctx, proj.ID)

	msg, err := s.store.CreateMessage(ctx, proj.ID, sender, channel, content, externalID)
	if err != nil {
		return messagePipelineResult{}, err
	}

	if sender != "client" {
		return messagePipelineResult{Message: msg, Project: proj}, nil
	}

	pipelineTraces := make([]models.AgentTrace, 0, 4)

	// Step 1: classify_request
	t1 := time.Now()
	cls, err := s.agent.ClassifyRequest(ctx, proj, history, content)
	if err != nil {
		return messagePipelineResult{}, err
	}
	msg, err = s.store.UpdateMessageClassification(ctx, msg.ID, cls.Classification, cls.Reasoning)
	if err != nil {
		return messagePipelineResult{}, err
	}
	trace1, _ := s.store.CreateAgentTrace(ctx, proj.ID, &msg.ID, 1, "classify_request",
		map[string]any{"client_message": content, "revisions_used": proj.RevisionsUsed, "revision_quota": proj.RevisionQuota},
		cls, "DONE", int(time.Since(t1).Milliseconds()),
	)
	pipelineTraces = append(pipelineTraces, trace1)

	if cls.Classification == models.ClassInScope {
		used, err := s.store.IncrementRevisionsUsed(ctx, proj.ID)
		if err == nil {
			proj.RevisionsUsed = used
		}
		return messagePipelineResult{
			Message:     msg,
			Project:     proj,
			AgentTraces: pipelineTraces,
		}, nil
	}

	// Step 2: estimate_cost
	t2 := time.Now()
	est, err := s.agent.EstimateWork(ctx, proj, content)
	if err != nil {
		return messagePipelineResult{}, err
	}
	trace2, _ := s.store.CreateAgentTrace(ctx, proj.ID, &msg.ID, 2, "estimate_cost",
		map[string]any{"pricing_mode": proj.PricingMode, "contract_value": proj.ContractValue, "hourly_rate": proj.HourlyRate},
		est, "DONE", int(time.Since(t2).Milliseconds()),
	)
	pipelineTraces = append(pipelineTraces, trace2)

	// Step 3: read_calendar
	t3 := time.Now()
	profile, _ := s.store.GetDefaultProfile(ctx)
	suggestedDeadline, delayDays, collided := agent.SuggestDeadline(proj.InitialDeadline, est.EstimatedHours, profile.BusySlots, time.Now())
	calSource := "demo_schedule"
	if profile.CalendarConnected {
		calSource = "google_calendar"
	}
	trace3, _ := s.store.CreateAgentTrace(ctx, proj.ID, &msg.ID, 3, "read_calendar",
		map[string]any{"initial_deadline": proj.InitialDeadline, "estimated_hours": est.EstimatedHours},
		map[string]any{"source": calSource, "suggested_new_deadline": suggestedDeadline, "delay_days": delayDays, "collided_busy_slots": collided},
		"DONE", int(time.Since(t3).Milliseconds()),
	)
	pipelineTraces = append(pipelineTraces, trace3)

	// Step 4: Approval Gate (Human-in-the-Loop — agen BERHENTI di sini!)
	drafts := agent.DraftMessagesByTone(proj, est.Summary, est.RecommendedFee, suggestedDeadline, cls.Classification)
	defaultTone := "warm"
	defaultDraft := drafts[defaultTone]

	co, err := s.store.CreateChangeOrder(ctx, models.ChangeOrder{
		ProjectID:        proj.ID,
		SourceMessageID:  &msg.ID,
		Summary:          est.Summary,
		ComplexityTier:   &est.ComplexityTier,
		EstimatedHours:   est.EstimatedHours,
		AdditionalFee:    est.RecommendedFee,
		ProposedDeadline: &suggestedDeadline,
		Tone:             &defaultTone,
		DraftedMessage:   &defaultDraft,
	})
	if err != nil {
		return messagePipelineResult{}, err
	}

	trace4, _ := s.store.CreateAgentTrace(ctx, proj.ID, &msg.ID, 4, "approval_gate",
		map[string]any{"change_order_id": co.ID, "recommended_fee": est.RecommendedFee, "proposed_deadline": suggestedDeadline},
		map[string]any{"action": "HOLD_OUTBOUND", "message": "Menunggu persetujuan freelancer sebelum membuat PDF/link atau mengirim pesan ke klien."},
		"WAITING_HUMAN_APPROVAL", 0,
	)
	pipelineTraces = append(pipelineTraces, trace4)

	_ = s.store.CreateNotification(
		ctx, &proj.ID, &co.ID, "scope_creep",
		fmt.Sprintf("%s terdeteksi di %s", cls.Classification, proj.Title),
		fmt.Sprintf("Estimasi %s (%s). Menunggu keputusan Approval Gate kamu.", agent.FormatIDR(co.AdditionalFee), est.Summary),
	)

	return messagePipelineResult{
		Message:      msg,
		Project:      proj,
		AgentTraces:  pipelineTraces,
		ChangeOrder:  &co,
		DraftsByTone: drafts,
	}, nil
}

func fallbackStr(val, fallback string) string {
	if strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return fallback
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}

const maxBriefUploadBytes = 2 << 20 // 2 MB

func parseExtractScopeMultipart(c fiber.Ctx) (extractScopeRequest, error) {
	var req extractScopeRequest
	req.RawBrief = c.FormValue("raw_brief")
	req.Title = c.FormValue("title")
	req.ClientName = c.FormValue("client_name")
	req.ClientWhatsApp = c.FormValue("client_whatsapp")
	req.PricingMode = c.FormValue("pricing_mode")
	req.Save = strings.EqualFold(c.FormValue("save"), "true") || c.FormValue("save") == "1"

	if v := strings.TrimSpace(c.FormValue("hourly_rate")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			req.HourlyRate = n
		}
	}
	if v := strings.TrimSpace(c.FormValue("contract_value")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			req.ContractValue = n
		}
	}
	if v := strings.TrimSpace(c.FormValue("rate_card_id")); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			req.RateCardID = &n
		}
	}

	fh, err := c.FormFile("brief_file")
	if err != nil {
		fh, err = c.FormFile("file")
	}
	if err == nil && fh != nil {
		if fh.Size > maxBriefUploadBytes {
			return req, fmt.Errorf("ukuran file maksimal 2 MB")
		}
		f, err := fh.Open()
		if err != nil {
			return req, fmt.Errorf("gagal membuka file brief")
		}
		defer f.Close()

		data, err := io.ReadAll(io.LimitReader(f, maxBriefUploadBytes+1))
		if err != nil {
			return req, fmt.Errorf("gagal membaca file brief")
		}
		if len(data) > maxBriefUploadBytes {
			return req, fmt.Errorf("ukuran file maksimal 2 MB")
		}

		ext := strings.ToLower(filepath.Ext(fh.Filename))
		var extracted string
		switch ext {
		case ".txt", ".md", ".csv":
			extracted = strings.TrimSpace(string(data))
		case ".pdf":
			txt, err := extractPDFPlainText(data)
			if err != nil {
				return req, err
			}
			extracted = txt
		default:
			return req, fmt.Errorf("format file harus .txt, .md, atau .pdf")
		}
		if extracted != "" {
			if strings.TrimSpace(req.RawBrief) != "" {
				req.RawBrief = strings.TrimSpace(req.RawBrief) + "\n\n" + extracted
			} else {
				req.RawBrief = extracted
			}
		}
	}
	return req, nil
}

func extractPDFPlainText(data []byte) (txt string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("file PDF tidak valid atau tidak terbaca")
		}
	}()
	r, err := ledongpdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("gagal membaca PDF: pastikan file tidak terenkripsi")
	}
	plain, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("gagal mengekstrak teks dari PDF")
	}
	out, err := io.ReadAll(plain)
	if err != nil {
		return "", fmt.Errorf("gagal membaca teks PDF")
	}
	cleaned := strings.TrimSpace(string(out))
	if cleaned == "" {
		return "", fmt.Errorf("PDF tidak berisi teks yang dapat diekstrak (hindari PDF hasil scan gambar)")
	}
	return cleaned, nil
}
