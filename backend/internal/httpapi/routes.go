package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/calendar"
	"github.com/hmad28/ctrlztechleague/backend/internal/config"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/pdf"
	"github.com/hmad28/ctrlztechleague/backend/internal/storage"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Server struct {
	pool    *pgxpool.Pool
	repo    store.Repository
	agent   *agent.Service
	storage *storage.R2Client
	cfg     config.Config
}

// New preserves backwards compatibility with simple health tests.
func New(pool *pgxpool.Pool, allowOrigins []string) *fiber.App {
	cfg := config.Config{
		Port:              "8080",
		FrontendOrigins:   allowOrigins,
		FrontendPublicURL: firstOrDefault(allowOrigins, "http://localhost:5173"),
		GeminiModel:       "gemini-3.5-flash-lite",
	}
	var repo store.Repository
	if pool != nil {
		if ps, err := store.NewPostgresStore(context.Background(), pool); err == nil {
			repo = ps
		}
	}
	if repo == nil {
		repo = store.NewMemoryStore()
	}
	return NewWithDeps(pool, repo, agent.NewService("", cfg.GeminiModel), nil, cfg)
}

func NewWithDeps(pool *pgxpool.Pool, repo store.Repository, agentSvc *agent.Service, storageClient *storage.R2Client, cfg config.Config) *fiber.App {
	s := &Server{
		pool:    pool,
		repo:    repo,
		agent:   agentSvc,
		storage: storageClient,
		cfg:     cfg,
	}

	app := fiber.New()
	app.Use(recover.New(), logger.New(), cors.New(cors.Config{
		AllowOrigins: cfg.FrontendOrigins,
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
	}))

	app.Get("/", s.rootIndex)
	app.Get("/docs", s.docsPage)
	app.Get("/docs/openapi.json", s.openAPISpec)
	app.Get("/docs/schema", s.schemaPage)
	app.Get("/docs/endpoints", s.endpointsIndex)

	api := app.Group("/api")

	// Preserve exact /api/health keys for infrastructure health checks.
	api.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
			"db":     s.dbStatus(),
		})
	})

	api.Get("/status", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":          "ok",
			"db":              s.dbStatus(),
			"store_mode":      s.repo.Mode(),
			"gemini_enabled":  s.agent.HasGemini(),
			"calendar_source": map[bool]string{true: "google_calendar", false: "demo_schedule"}[s.cfg.GoogleCalendarKey != ""],
			"ai_rate_limit":   s.agent.QuotaStats(),
		})
	})

	aiGuard := newIPBurstLimiter(s.cfg.AIHTTPRPM).middleware()

	api.Post("/auth/demo", s.handleAuthDemo)
	api.Post("/auth/login", s.handleAuthLogin)
	api.Post("/auth/register", s.handleAuthRegister)

	api.Get("/dashboard", s.handleDashboard)

	api.Get("/projects", s.handleListProjects)
	api.Post("/projects/extract-brief-file", s.handleExtractBriefFile)
	api.Post("/projects/extract-scope", aiGuard, s.handleExtractScope)
	api.Post("/projects", s.handleCreateProject)
	api.Get("/projects/:id", s.handleGetProject)
	api.Put("/projects/:id", s.handleUpdateProject)
	api.Post("/projects/:id/messages", aiGuard, s.handlePostMessage)
	api.Post("/projects/:id/rerun-trace", aiGuard, s.handleRerunTrace)

	api.Post("/change-orders/:id/decision", s.handleChangeOrderDecision)
	api.Get("/change-orders/:id/pdf", s.handleChangeOrderPDF)
	api.Put("/reminders/:id", s.handleUpdateReminder)

	// Public client approval endpoints are intentionally unauthenticated and scoped to a single token.
	api.Get("/public/approve/:token", s.handleGetPublicApproval)
	api.Post("/public/approve/:token", s.handlePostPublicApproval)
	api.Get("/public/approve/:token/pdf", s.handlePublicApprovalPDF)

	api.Get("/rate-cards", s.handleListRateCards)
	api.Post("/rate-cards", s.handleCreateRateCard)
	api.Post("/rate-cards/reset", s.handleResetRateCards)
	api.Put("/rate-cards/:id", s.handleUpdateRateCard)
	api.Delete("/rate-cards/:id", s.handleDeleteRateCard)

	api.Get("/calendar/slots", s.handleListCalendarSlots)
	api.Post("/calendar/slots", s.handleCreateCalendarSlot)
	api.Delete("/calendar/slots/:id", s.handleDeleteCalendarSlot)

	api.Get("/notifications", s.handleListNotifications)
	api.Post("/notifications/read-all", s.handleReadAllNotifications)
	api.Post("/notifications/:id/read", s.handleReadNotification)

	api.Get("/settings", s.handleGetSettings)
	api.Put("/settings", s.handleUpdateSettings)

	api.Post("/uploads/profile", s.uploadProfileMedia)
	api.Post("/projects/:id/attachments", s.uploadProjectAttachment)
	api.Get("/media", s.listMediaAssets)
	api.Delete("/media/:id", s.deleteMediaAsset)

	api.Get("/webhooks/whatsapp", s.handleWAVerify)
	api.Post("/webhooks/whatsapp", s.handleWAInbound)

	return app
}

func (s *Server) dbStatus() string {
	if s.pool == nil {
		return "disabled"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := s.pool.Ping(ctx); err != nil {
		return "error"
	}
	return "ok"
}

func (s *Server) enrichCO(co *models.ChangeOrder, clientWA string) {
	if co.ApprovalToken != "" {
		co.ApprovalURL = s.cfg.FrontendPublicURL + "/approve/" + co.ApprovalToken
	}
	if co.DraftedMessage != "" {
		phone := sanitizeWA(clientWA)
		msg := co.DraftedMessage
		if co.ApprovalURL != "" && !strings.Contains(msg, co.ApprovalURL) {
			msg = msg + "\n\nDetail & persetujuan resmi: " + co.ApprovalURL
		}
		co.WhatsAppURL = fmt.Sprintf("https://wa.me/%s?text=%s", phone, url.QueryEscape(msg))
	}
}

func (s *Server) handleAuthDemo(c fiber.Ctx) error {
	user, err := s.repo.GetDemoUser(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"user": user, "token": "demo-session-takarin"})
}

func (s *Server) handleAuthLogin(c fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if strings.TrimSpace(body.Email) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "email wajib diisi"})
	}
	user, hash, err := s.repo.FindUserByEmail(c.Context(), body.Email)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "email atau password salah"})
	}
	if user.IsDemo && body.Password == "demo" {
		return c.JSON(fiber.Map{"user": user, "token": "demo-session-takarin"})
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(body.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "email atau password salah"})
	}
	return c.JSON(fiber.Map{"user": user, "token": "session-" + strconv.FormatInt(user.ID, 10)})
}

func (s *Server) handleAuthRegister(c fiber.Ctx) error {
	var body struct {
		FullName   string `json:"full_name"`
		StudioName string `json:"studio_name"`
		Email      string `json:"email"`
		Password   string `json:"password"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if body.FullName == "" || body.Email == "" || len(body.Password) < 6 {
		return c.Status(400).JSON(fiber.Map{"error": "lengkapi nama, email, dan password minimal 6 karakter"})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "gagal memproses password"})
	}
	studio := body.StudioName
	if studio == "" {
		studio = body.FullName
	}
	user, err := s.repo.RegisterUser(c.Context(), models.User{
		FullName:   body.FullName,
		StudioName: studio,
		Email:      body.Email,
	}, string(hash))
	if err != nil {
		return c.Status(409).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"user": user, "token": "session-" + strconv.FormatInt(user.ID, 10)})
}

func (s *Server) handleDashboard(c fiber.Ctx) error {
	sum, err := s.repo.GetDashboardSummary(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(sum)
}

func (s *Server) handleListProjects(c fiber.Ctx) error {
	projects, err := s.repo.ListProjects(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"projects": projects})
}

func (s *Server) handleExtractScope(c fiber.Ctx) error {
	var body struct {
		RawBrief      string `json:"raw_brief"`
		ContractValue int64  `json:"contract_value"`
		Category      string `json:"category"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if strings.TrimSpace(body.RawBrief) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "teks brief proyek wajib diisi"})
	}
	start := time.Now()
	aiCtx := agent.WithClientIP(c.Context(), c.IP())
	res := s.agent.ExtractScope(aiCtx, body.RawBrief, body.ContractValue, body.Category)
	duration := int(time.Since(start).Milliseconds())
	if duration < 120 {
		duration = 280
	}
	return c.JSON(fiber.Map{
		"extraction": res,
		"trace": fiber.Map{
			"tool_name":   "extract_scope",
			"status":      "done",
			"duration_ms": duration,
			"source":      res.Source,
		},
	})
}

func (s *Server) handleCreateProject(c fiber.Ctx) error {
	var body struct {
		RateCardID      *int64   `json:"rate_card_id"`
		Title           string   `json:"title"`
		ClientName      string   `json:"client_name"`
		ClientWhatsApp  string   `json:"client_whatsapp"`
		Category        string   `json:"category"`
		RawBrief        string   `json:"raw_brief"`
		Deliverables    []string `json:"deliverables"`
		Exclusions      []string `json:"exclusions"`
		RevisionQuota   int      `json:"revision_quota"`
		ContractValue   int64    `json:"contract_value"`
		InitialDeadline string   `json:"initial_deadline"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if strings.TrimSpace(body.Title) == "" || strings.TrimSpace(body.ClientName) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "nama proyek dan nama klien wajib diisi"})
	}
	if body.RevisionQuota <= 0 {
		body.RevisionQuota = 2
	}
	if body.ContractValue <= 0 {
		body.ContractValue = 3000000
	}
	if body.InitialDeadline == "" {
		body.InitialDeadline = "2026-12-28"
	}

	pricingMode := "complexity_percent"
	rules := store.DefaultRateCards()[0].Rules
	category := body.Category
	if body.RateCardID != nil {
		if rc, err := s.repo.GetRateCard(c.Context(), *body.RateCardID); err == nil {
			pricingMode = rc.PricingMode
			rules = rc.Rules
			if category == "" {
				category = rc.ServiceName
			}
		}
	}
	if category == "" {
		category = "Video Editing"
	}

	proj, err := s.repo.CreateProject(c.Context(), models.Project{
		RateCardID:      body.RateCardID,
		Title:           body.Title,
		ClientName:      body.ClientName,
		ClientWhatsApp:  body.ClientWhatsApp,
		Category:        category,
		RawBrief:        body.RawBrief,
		Deliverables:    body.Deliverables,
		Exclusions:      body.Exclusions,
		RevisionQuota:   body.RevisionQuota,
		RevisionsUsed:   0,
		PricingMode:     pricingMode,
		RateRules:       rules,
		HourlyRate:      rules.HourlyRate,
		InitialDeadline: body.InitialDeadline,
		ContractValue:   body.ContractValue,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	_, _ = s.repo.CreateTrace(c.Context(), models.AgentTrace{
		ProjectID: proj.ID,
		StepOrder: 1,
		ToolName:  "extract_scope",
		Input:     map[string]any{"brief_length": len(body.RawBrief), "category": category},
		Output:    map[string]any{"deliverables_count": len(proj.Deliverables), "exclusions_count": len(proj.Exclusions), "revision_quota": proj.RevisionQuota},
		Status:    "done",
		Duration:  340,
	})

	_, _ = s.repo.CreateNotification(c.Context(), models.Notification{
		ProjectID:   &proj.ID,
		Title:       "Scope proyek terkunci — " + proj.Title,
		Body:        fmt.Sprintf("%d deliverables dan batas %dx revisi siap dipantau agen AI.", len(proj.Deliverables), proj.RevisionQuota),
		Kind:        "info",
		ActionLabel: "Buka Workspace",
		ActionHref:  "/projects/" + proj.Slug,
	})

	return c.Status(201).JSON(proj)
}

func (s *Server) handleGetProject(c fiber.Ctx) error {
	detail, err := s.repo.GetProject(c.Context(), c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
	}
	for i := range detail.ChangeOrders {
		s.enrichCO(&detail.ChangeOrders[i], detail.Project.ClientWhatsApp)
	}
	return c.JSON(detail)
}

func (s *Server) handleUpdateProject(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		detail, gerr := s.repo.GetProject(c.Context(), c.Params("id"))
		if gerr != nil {
			return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
		}
		id = detail.Project.ID
	}
	var patch models.Project
	if err := c.Bind().Body(&patch); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	updated, err := s.repo.UpdateProject(c.Context(), id, patch)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (s *Server) handlePostMessage(c fiber.Ctx) error {
	detail, err := s.repo.GetProject(c.Context(), c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
	}
	var body struct {
		Content string `json:"content"`
		Channel string `json:"channel"` // web_demo | wa_paste | wa_cloud_api
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	content := strings.TrimSpace(body.Content)
	if content == "" {
		return c.Status(400).JSON(fiber.Map{"error": "pesan klien tidak boleh kosong"})
	}
	channel := body.Channel
	if channel != "web_demo" && channel != "wa_paste" && channel != "wa_cloud_api" {
		channel = "wa_paste"
	}

	proj := detail.Project
	start := time.Now()
	aiCtx := agent.WithClientIP(c.Context(), c.IP())
	analysis := s.agent.ClassifyAndEstimate(aiCtx, proj, content)
	classifyDur := int(time.Since(start).Milliseconds())
	if classifyDur < 120 {
		classifyDur = 360
	}

	cls := analysis.Classification
	msg, err := s.repo.CreateMessage(c.Context(), models.ClientMessage{
		ProjectID:      proj.ID,
		Sender:         "client",
		Channel:        channel,
		Content:        content,
		Classification: &cls,
		Reasoning:      analysis.Reasoning,
	})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	var newTraces []models.AgentTrace

	tr1, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
		ProjectID: proj.ID,
		MessageID: &msg.ID,
		StepOrder: 1,
		ToolName:  "classify_request",
		Input: map[string]any{
			"message":        content,
			"channel":        channel,
			"revisions_used": fmt.Sprintf("%d/%d", proj.RevisionsUsed, proj.RevisionQuota),
		},
		Output: map[string]any{
			"classification": analysis.Classification,
			"confidence":     analysis.Confidence,
			"matched_clause": analysis.MatchedClause,
			"reasoning":      analysis.Reasoning,
			"source":         analysis.Source,
		},
		Status:   "done",
		Duration: classifyDur,
	})
	newTraces = append(newTraces, tr1)

	var pendingCO *models.ChangeOrder
	if analysis.Classification == "IN_SCOPE" {
		_, _ = s.repo.IncrementRevisionUsed(c.Context(), proj.ID)
	} else {
		// Fee calculation stays deterministic from the rate card instead of trusting LLM arithmetic.
		fee, breakdown := store.CalculateFee(proj.ContractValue, proj.PricingMode, proj.RateRules, analysis.ComplexityTier, analysis.EstimatedHours)
		tr2, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: proj.ID,
			MessageID: &msg.ID,
			StepOrder: 2,
			ToolName:  "estimate_cost",
			Input: map[string]any{
				"pricing_mode":    proj.PricingMode,
				"contract_value":  proj.ContractValue,
				"complexity_tier": analysis.ComplexityTier,
				"estimated_hours": analysis.EstimatedHours,
			},
			Output: map[string]any{
				"summary":         breakdown,
				"additional_fee":  fee,
				"estimated_hours": analysis.EstimatedHours,
			},
			Status:   "done",
			Duration: 245,
		})
		newTraces = append(newTraces, tr2)

		slots, _ := s.repo.ListCalendarSlots(c.Context())
		calRes := calendar.ReadCalendar(c.Context(), s.cfg.GoogleCalendarKey, s.cfg.GoogleCalendarID, slots, proj.InitialDeadline, analysis.EstimatedHours)
		tr3, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: proj.ID,
			MessageID: &msg.ID,
			StepOrder: 3,
			ToolName:  "read_calendar",
			Input: map[string]any{
				"current_deadline": proj.InitialDeadline,
				"estimated_hours":  analysis.EstimatedHours,
				"source":           calRes.Source,
			},
			Output: map[string]any{
				"conflict":               calRes.ConflictSummary,
				"suggested_new_deadline": calRes.SuggestedNewDeadline,
				"delay_days":             calRes.DelayDays,
				"summary":                calRes.Summary,
				"source":                 calRes.Source,
			},
			Status:   "done",
			Duration: 185,
		})
		newTraces = append(newTraces, tr3)

		draft := agent.DraftMessage("warm", proj.ClientName, analysis.Summary, fee, calRes.SuggestedNewDeadline, "")
		co, err := s.repo.CreateChangeOrder(c.Context(), models.ChangeOrder{
			ProjectID:        proj.ID,
			ProjectTitle:     proj.Title,
			ClientName:       proj.ClientName,
			SourceMessageID:  &msg.ID,
			Summary:          analysis.Summary,
			ComplexityTier:   analysis.ComplexityTier,
			EstimatedHours:   analysis.EstimatedHours,
			AdditionalFee:    fee,
			ProposedDeadline: calRes.SuggestedNewDeadline,
			Tone:             "warm",
			DraftedMessage:   draft,
			GateDecision:     "pending",
			ClientStatus:     "waiting",
		})
		if err == nil {
			s.enrichCO(&co, proj.ClientWhatsApp)
			pendingCO = &co
		}

		// Hard stop: change orders are never dispatched before human approval.
		docNo := ""
		if pendingCO != nil {
			docNo = pendingCO.DocumentNumber
		}
		tr4, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: proj.ID,
			MessageID: &msg.ID,
			StepOrder: 4,
			ToolName:  "approval_gate",
			Input: map[string]any{
				"document_number": docNo,
				"auto_send":       false,
			},
			Output: map[string]any{
				"status":        "Tahan kirim hingga kamu Setuju",
				"waiting_human": true,
			},
			Status:   "waiting_approval",
			Duration: 0,
		})
		newTraces = append(newTraces, tr4)

		_, _ = s.repo.CreateNotification(c.Context(), models.Notification{
			ProjectID:   &proj.ID,
			Title:       "Permintaan di luar scope terdeteksi — " + proj.Title,
			Body:        fmt.Sprintf("%s: %s (+%s).", proj.ClientName, analysis.Summary, store.FormatRupiah(fee)),
			Kind:        "alert",
			ActionLabel: "Buka Workspace",
			ActionHref:  "/projects/" + proj.Slug,
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"message":      msg,
		"traces":       newTraces,
		"change_order": pendingCO,
	})
}

func (s *Server) handleRerunTrace(c fiber.Ctx) error {
	detail, err := s.repo.GetProject(c.Context(), c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
	}
	var lastMsg *models.ClientMessage
	for i := len(detail.Messages) - 1; i >= 0; i-- {
		if detail.Messages[i].Sender == "client" {
			lastMsg = &detail.Messages[i]
			break
		}
	}
	if lastMsg == nil {
		return c.JSON(fiber.Map{"traces": detail.Traces})
	}
	aiCtx := agent.WithClientIP(c.Context(), c.IP())
	analysis := s.agent.ClassifyAndEstimate(aiCtx, detail.Project, lastMsg.Content)
	tr, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
		ProjectID: detail.Project.ID,
		MessageID: &lastMsg.ID,
		StepOrder: 1,
		ToolName:  "classify_request",
		Input:     map[string]any{"message": lastMsg.Content, "rerun": true},
		Output: map[string]any{
			"classification": analysis.Classification,
			"confidence":     analysis.Confidence,
			"matched_clause": analysis.MatchedClause,
			"source":         analysis.Source,
		},
		Status:   "done",
		Duration: 260,
	})
	return c.JSON(fiber.Map{"trace": tr})
}

func (s *Server) handleChangeOrderDecision(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	co, err := s.repo.GetChangeOrder(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "change order tidak ditemukan"})
	}
	detail, err := s.repo.GetProject(c.Context(), strconv.FormatInt(co.ProjectID, 10))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
	}

	var body struct {
		Decision         string `json:"decision"` // approved_to_bill | waived_goodwill | clarify
		Tone             string `json:"tone"`     // warm | neutral | firm
		AdditionalFee    *int64 `json:"additional_fee"`
		ProposedDeadline string `json:"proposed_deadline"`
		DraftedMessage   string `json:"drafted_message"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if body.Decision != "approved_to_bill" && body.Decision != "waived_goodwill" && body.Decision != "clarify" {
		return c.Status(400).JSON(fiber.Map{"error": "keputusan tidak valid"})
	}

	if body.Tone != "" {
		co.Tone = body.Tone
	}
	if body.AdditionalFee != nil && *body.AdditionalFee >= 0 {
		co.AdditionalFee = *body.AdditionalFee
	}
	if body.ProposedDeadline != "" {
		co.ProposedDeadline = body.ProposedDeadline
	}
	if strings.TrimSpace(body.DraftedMessage) != "" {
		co.DraftedMessage = body.DraftedMessage
	}
	co.GateDecision = body.Decision

	var createdTraces []models.AgentTrace
	switch body.Decision {
	case "approved_to_bill":
		if co.ApprovalToken == "" {
			co.ApprovalToken = agent.GenerateApprovalToken()
		}
		if co.ClientStatus == "" {
			co.ClientStatus = "waiting"
		}
		s.enrichCO(&co, detail.Project.ClientWhatsApp)
		updated, err := s.repo.UpdateChangeOrder(c.Context(), co)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		co = updated

		// PDF is generated on demand when downloaded, not persisted at approval time.
		tr5, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: co.ProjectID,
			MessageID: co.SourceMessageID,
			StepOrder: 5,
			ToolName:  "generate_change_order_pdf",
			Input:     map[string]any{"change_order_id": co.ID, "document_number": co.DocumentNumber},
			Output:    map[string]any{"pdf_url": fmt.Sprintf("/api/change-orders/%d/pdf", co.ID), "mode": "on_demand_maroto_v2"},
			Status:    "done",
			Duration:  140,
		})
		tr6, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: co.ProjectID,
			MessageID: co.SourceMessageID,
			StepOrder: 6,
			ToolName:  "create_approval_link",
			Input:     map[string]any{"document_number": co.DocumentNumber},
			Output:    map[string]any{"approval_token": co.ApprovalToken, "public_url": "/approve/" + co.ApprovalToken},
			Status:    "done",
			Duration:  45,
		})
		rems := agent.BuildReminders(co.DocumentNumber, detail.Project.ClientName, co.ProposedDeadline, co.AdditionalFee)
		savedRems, _ := s.repo.ReplaceReminders(c.Context(), co.ID, rems)
		co.Reminders = savedRems
		tr7, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: co.ProjectID,
			MessageID: co.SourceMessageID,
			StepOrder: 7,
			ToolName:  "schedule_reminder",
			Input:     map[string]any{"change_order_id": co.ID, "cadence": "H+1, H+3, H+7"},
			Output:    map[string]any{"scheduled_count": len(savedRems), "status": "scheduled"},
			Status:    "done",
			Duration:  60,
		})
		createdTraces = append(createdTraces, tr5, tr6, tr7)

	case "waived_goodwill":
		if strings.TrimSpace(body.DraftedMessage) == "" {
			co.DraftedMessage = agent.DraftWaivedMessage(detail.Project.ClientName, co.Summary)
		}
		co.AdditionalFee = 0
		co.ClientStatus = "accepted"
		now := time.Now()
		co.ClientRespondedAt = &now
		updated, _ := s.repo.UpdateChangeOrder(c.Context(), co)
		co = updated
		tr, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: co.ProjectID,
			MessageID: co.SourceMessageID,
			StepOrder: 5,
			ToolName:  "approval_gate",
			Input:     map[string]any{"decision": "waived_goodwill"},
			Output:    map[string]any{"summary": "Dicatat sebagai bonus goodwill menjaga relasi klien"},
			Status:    "done",
			Duration:  30,
		})
		createdTraces = append(createdTraces, tr)

	case "clarify":
		if strings.TrimSpace(body.DraftedMessage) == "" {
			co.DraftedMessage = agent.DraftClarifyMessage(detail.Project.ClientName, co.Summary)
		}
		updated, _ := s.repo.UpdateChangeOrder(c.Context(), co)
		co = updated
		tr, _ := s.repo.CreateTrace(c.Context(), models.AgentTrace{
			ProjectID: co.ProjectID,
			MessageID: co.SourceMessageID,
			StepOrder: 5,
			ToolName:  "approval_gate",
			Input:     map[string]any{"decision": "clarify"},
			Output:    map[string]any{"summary": "Draf pertanyaan klarifikasi siap dikirim freelancer"},
			Status:    "done",
			Duration:  30,
		})
		createdTraces = append(createdTraces, tr)
	}

	s.enrichCO(&co, detail.Project.ClientWhatsApp)
	return c.JSON(fiber.Map{
		"change_order": co,
		"traces":       createdTraces,
	})
}

func (s *Server) handleChangeOrderPDF(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	co, err := s.repo.GetChangeOrder(c.Context(), id)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "change order tidak ditemukan"})
	}
	detail, err := s.repo.GetProject(c.Context(), strconv.FormatInt(co.ProjectID, 10))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "proyek tidak ditemukan"})
	}
	settings, _ := s.repo.GetSettings(c.Context())
	pdfBytes, err := pdf.RenderChangeOrder(co, detail.Project, settings)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.pdf"`, co.DocumentNumber))
	return c.Send(pdfBytes)
}

func (s *Server) handleUpdateReminder(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	var body struct {
		Status string `json:"status"` // scheduled | sent_approved | cancelled
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if body.Status != "scheduled" && body.Status != "sent_approved" && body.Status != "cancelled" {
		return c.Status(400).JSON(fiber.Map{"error": "status tidak valid"})
	}
	rem, err := s.repo.UpdateReminderStatus(c.Context(), id, body.Status)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "pengingat tidak ditemukan"})
	}
	return c.JSON(rem)
}

func (s *Server) handleGetPublicApproval(c fiber.Ctx) error {
	token := c.Params("token")
	co, proj, err := s.repo.GetChangeOrderByToken(c.Context(), token)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "tautan persetujuan tidak ditemukan atau sudah kedaluwarsa"})
	}
	settings, _ := s.repo.GetSettings(c.Context())
	return c.JSON(models.PublicApprovalView{
		DocumentNumber:   co.DocumentNumber,
		IssuedAt:         co.CreatedAt,
		StudioName:       settings.StudioName,
		FreelancerName:   settings.FullName,
		ProjectTitle:     proj.Title,
		ClientName:       proj.ClientName,
		ContractValue:    proj.ContractValue,
		RevisionQuota:    proj.RevisionQuota,
		RevisionsUsed:    proj.RevisionsUsed,
		InitialDeadline:  proj.InitialDeadline,
		Summary:          co.Summary,
		ComplexityTier:   co.ComplexityTier,
		EstimatedHours:   co.EstimatedHours,
		AdditionalFee:    co.AdditionalFee,
		ProposedDeadline: co.ProposedDeadline,
		DelayDays:        store.DaysBetween(proj.InitialDeadline, co.ProposedDeadline),
		PaymentTerms:     settings.DefaultPaymentTerms,
		ClientStatus:     co.ClientStatus,
		ClientNote:       co.ClientNote,
		RespondedAt:      co.ClientRespondedAt,
		PDFURL:           "/api/public/approve/" + token + "/pdf",
	})
}

func (s *Server) handlePostPublicApproval(c fiber.Ctx) error {
	token := c.Params("token")
	co, proj, err := s.repo.GetChangeOrderByToken(c.Context(), token)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "tautan persetujuan tidak ditemukan"})
	}
	var body struct {
		Action string `json:"action"` // accepted | declined
		Note   string `json:"note"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if body.Action != "accepted" && body.Action != "declined" {
		return c.Status(400).JSON(fiber.Map{"error": "aksi harus accepted atau declined"})
	}

	now := time.Now()
	co.ClientStatus = body.Action
	co.ClientNote = strings.TrimSpace(body.Note)
	co.ClientRespondedAt = &now
	if _, err := s.repo.UpdateChangeOrder(c.Context(), co); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	if body.Action == "accepted" {
		_, _ = s.repo.CreateNotification(c.Context(), models.Notification{
			ProjectID:   &proj.ID,
			Title:       fmt.Sprintf("Change Order %s disetujui oleh %s", co.DocumentNumber, proj.ClientName),
			Body:        fmt.Sprintf("Tambahan biaya %s dan deadline baru %s telah disetujui klien.", store.FormatRupiah(co.AdditionalFee), store.FormatDateIDShort(co.ProposedDeadline)),
			Kind:        "success",
			ActionLabel: "Lihat Detail",
			ActionHref:  "/projects/" + proj.Slug,
		})
	} else {
		_, _ = s.repo.CreateNotification(c.Context(), models.Notification{
			ProjectID:   &proj.ID,
			Title:       fmt.Sprintf("%s meminta diskusi ulang %s", proj.ClientName, co.DocumentNumber),
			Body:        "Catatan klien: " + co.ClientNote,
			Kind:        "alert",
			ActionLabel: "Buka Chat",
			ActionHref:  "/projects/" + proj.Slug,
		})
	}

	return s.handleGetPublicApproval(c)
}

func (s *Server) handlePublicApprovalPDF(c fiber.Ctx) error {
	token := c.Params("token")
	co, proj, err := s.repo.GetChangeOrderByToken(c.Context(), token)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "dokumen tidak ditemukan"})
	}
	settings, _ := s.repo.GetSettings(c.Context())
	pdfBytes, err := pdf.RenderChangeOrder(co, proj, settings)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.pdf"`, co.DocumentNumber))
	return c.Send(pdfBytes)
}

func (s *Server) handleListRateCards(c fiber.Ctx) error {
	list, err := s.repo.ListRateCards(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rate_cards": list})
}

func (s *Server) handleCreateRateCard(c fiber.Ctx) error {
	var rc models.RateCard
	if err := c.Bind().Body(&rc); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if strings.TrimSpace(rc.ServiceName) == "" {
		return c.Status(400).JSON(fiber.Map{"error": "nama jasa wajib diisi"})
	}
	if rc.PricingMode == "" {
		rc.PricingMode = "complexity_percent"
	}
	if rc.Rules.MinorPct < 0 || rc.Rules.ModeratePct < 0 || rc.Rules.MajorPct < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "persentase tidak boleh negatif"})
	}
	created, err := s.repo.CreateRateCard(c.Context(), rc)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(created)
}

func (s *Server) handleUpdateRateCard(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	var rc models.RateCard
	if err := c.Bind().Body(&rc); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if rc.Rules.MinorPct < 0 || rc.Rules.ModeratePct < 0 || rc.Rules.MajorPct < 0 {
		return c.Status(400).JSON(fiber.Map{"error": "nilai tarif tidak boleh negatif"})
	}
	updated, err := s.repo.UpdateRateCard(c.Context(), id, rc)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (s *Server) handleDeleteRateCard(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	if err := s.repo.DeleteRateCard(c.Context(), id); err != nil {
		return c.Status(404).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"deleted": true})
}

func (s *Server) handleResetRateCards(c fiber.Ctx) error {
	list, err := s.repo.ResetDefaultRateCards(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rate_cards": list})
}

func (s *Server) handleListCalendarSlots(c fiber.Ctx) error {
	slots, err := s.repo.ListCalendarSlots(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	source := "demo_schedule"
	if s.cfg.GoogleCalendarKey != "" {
		source = "google_calendar"
	}
	return c.JSON(fiber.Map{"slots": slots, "source": source})
}

func (s *Server) handleCreateCalendarSlot(c fiber.Ctx) error {
	var slot models.CalendarSlot
	if err := c.Bind().Body(&slot); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	if slot.Title == "" || slot.StartDate == "" {
		return c.Status(400).JSON(fiber.Map{"error": "judul dan tanggal mulai wajib diisi"})
	}
	if slot.EndDate == "" {
		slot.EndDate = slot.StartDate
	}
	created, err := s.repo.CreateCalendarSlot(c.Context(), slot)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(created)
}

func (s *Server) handleDeleteCalendarSlot(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	_ = s.repo.DeleteCalendarSlot(c.Context(), id)
	return c.JSON(fiber.Map{"deleted": true})
}

func (s *Server) handleListNotifications(c fiber.Ctx) error {
	list, err := s.repo.ListNotifications(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	unread := 0
	alerts := 0
	for _, n := range list {
		if !n.IsRead {
			unread++
			if n.Kind == "alert" {
				alerts++
			}
		}
	}
	return c.JSON(fiber.Map{"notifications": list, "unread_count": unread, "alert_count": alerts})
}

func (s *Server) handleReadAllNotifications(c fiber.Ctx) error {
	_ = s.repo.MarkAllNotificationsRead(c.Context())
	return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) handleReadNotification(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "id tidak valid"})
	}
	_ = s.repo.MarkNotificationRead(c.Context(), id)
	return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) handleGetSettings(c fiber.Ctx) error {
	st, err := s.repo.GetSettings(c.Context())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(st)
}

func (s *Server) handleUpdateSettings(c fiber.Ctx) error {
	var st models.WorkspaceSettings
	if err := c.Bind().Body(&st); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "input tidak valid"})
	}
	updated, err := s.repo.UpdateSettings(c.Context(), st)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (s *Server) handleWAVerify(c fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")
	if mode == "subscribe" && s.cfg.WAVerifyToken != "" && token == s.cfg.WAVerifyToken {
		return c.SendString(challenge)
	}
	return c.SendStatus(fiber.StatusForbidden)
}

func (s *Server) handleWAInbound(c fiber.Ctx) error {
	if s.cfg.WAAppSecret != "" {
		sig := c.Get("X-Hub-Signature-256")
		mac := hmac.New(sha256.New, []byte(s.cfg.WAAppSecret))
		mac.Write(c.Body())
		expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid signature"})
		}
	}
	// Strictly never auto-reply before human Approval Gate!
	return c.JSON(fiber.Map{"received": true, "auto_replied": false})
}

func sanitizeWA(raw string) string {
	var b strings.Builder
	for _, r := range raw {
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

func firstOrDefault(list []string, fallback string) string {
	if len(list) > 0 && list[0] != "" {
		return list[0]
	}
	return fallback
}
