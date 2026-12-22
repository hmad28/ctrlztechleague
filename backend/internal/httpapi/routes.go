package httpapi

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/storage"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Options struct {
	Pool                *pgxpool.Pool
	AllowOrigins        []string
	AppBaseURL          string
	Agent               *agent.Service
	Storage             *storage.R2Client
	WhatsAppVerifyToken string
	WhatsAppAppSecret   string
	AIRateLimitMax      int // batas request/menit untuk endpoint AI (default 20)
}

type Server struct {
	pool                *pgxpool.Pool
	store               *store.Store
	agent               *agent.Service
	storage             *storage.R2Client
	appBaseURL          string
	whatsappVerifyToken string
	whatsappAppSecret   string
}

// New merakit app Fiber dengan opsi default (kompatibel dengan test awal).
func New(pool *pgxpool.Pool, allowOrigins []string) *fiber.App {
	return NewWithOptions(Options{
		Pool:         pool,
		AllowOrigins: allowOrigins,
		AppBaseURL:   "http://localhost:5173",
	})
}

func NewWithOptions(opts Options) *fiber.App {
	app := fiber.New()
	app.Use(recover.New(), logger.New(), cors.New(cors.Config{AllowOrigins: opts.AllowOrigins}))

	ag := opts.Agent
	if ag == nil {
		ag = agent.NewService(context.Background(), "", "")
	}
	baseURL := strings.TrimRight(opts.AppBaseURL, "/")
	if baseURL == "" {
		baseURL = "http://localhost:5173"
	}

	var st *store.Store
	if opts.Pool != nil {
		st = store.New(opts.Pool)
	}

	srv := &Server{
		pool:                opts.Pool,
		store:               st,
		agent:               ag,
		storage:             opts.Storage,
		appBaseURL:          baseURL,
		whatsappVerifyToken: opts.WhatsAppVerifyToken,
		whatsappAppSecret:   opts.WhatsAppAppSecret,
	}

	api := app.Group("/api")
	api.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "db": dbStatus(opts.Pool)})
	})

	// Root API index & Dokumentasi interaktif (mirip portal developer API)
	app.Get("/", srv.rootIndex)
	app.Get("/docs", srv.docsPage)
	app.Get("/docs/openapi.json", srv.openAPISpec)
	app.Get("/docs/endpoints", srv.endpointsIndex)
	app.Get("/docs/schema", srv.schemaPage)

	aiMax := opts.AIRateLimitMax
	if aiMax <= 0 {
		aiMax = 20
	}
	aiLimiter := limiter.New(limiter.Config{
		Max:        aiMax,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c fiber.Ctx) string {
			if xff := strings.TrimSpace(c.Get("X-Forwarded-For")); xff != "" {
				return strings.TrimSpace(strings.Split(xff, ",")[0])
			}
			return c.IP()
		},
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Terlalu banyak permintaan ke agen AI, coba lagi dalam beberapa saat.",
			})
		},
	})

	// Auth demo & Studio Profile + Rate Cards + Notifikasi
	api.Post("/auth/demo-login", srv.requireDB, srv.demoLogin)
	api.Post("/auth/login", srv.requireDB, srv.login)
	api.Get("/profile", srv.requireDB, srv.getProfile)
	api.Put("/profile", srv.requireDB, srv.updateProfile)

	api.Get("/rate-cards", srv.requireDB, srv.listRateCards)
	api.Post("/rate-cards", srv.requireDB, srv.createRateCard)
	api.Put("/rate-cards/:id", srv.requireDB, srv.updateRateCard)
	api.Delete("/rate-cards/:id", srv.requireDB, srv.deleteRateCard)
	api.Post("/rate-cards/reset", srv.requireDB, srv.resetRateCards)

	api.Get("/notifications", srv.requireDB, srv.listNotifications)
	api.Post("/notifications/read", srv.requireDB, srv.markNotificationsRead)

	// Media Storage (Cloudflare R2)
	api.Post("/uploads/profile", srv.requireDB, srv.uploadProfileMedia)
	api.Post("/projects/:id/attachments", srv.requireDB, srv.uploadProjectAttachment)
	api.Get("/media", srv.requireDB, srv.listMediaAssets)
	api.Delete("/media/:id", srv.requireDB, srv.deleteMediaAsset)

	// Projects & Ekstraksi Scope & Chat Monitor
	api.Get("/projects", srv.requireDB, srv.listProjects)
	api.Post("/projects/extract-scope", aiLimiter, srv.extractScope)
	api.Post("/projects", srv.requireDB, srv.createProject)
	api.Get("/projects/:id", srv.requireDB, srv.getProjectWorkspace)
	api.Patch("/projects/:id", srv.requireDB, srv.updateProjectSettings)
	api.Delete("/projects/:id", srv.requireDB, srv.deleteProject)
	api.Post("/projects/:id/reset-demo", srv.requireDB, srv.resetDemoProject)
	api.Post("/projects/:id/messages", aiLimiter, srv.requireDB, srv.postProjectMessage)

	// Approval Gate, Change Order PDF & Reminders
	api.Post("/change-orders/:id/decision", srv.requireDB, srv.decideChangeOrder)
	api.Get("/change-orders/:id/pdf", srv.requireDB, srv.downloadChangeOrderPDF)
	api.Patch("/reminders/:id", srv.requireDB, srv.updateReminderStatus)

	// Public Client Approval (Tanpa Login)
	api.Get("/public/approve/:token", srv.requireDB, srv.getPublicApproval)
	api.Post("/public/approve/:token", srv.requireDB, srv.submitPublicApproval)

	// Meta WhatsApp Cloud API Webhook (Stretch)
	api.Get("/webhooks/whatsapp", srv.verifyWhatsAppWebhook)
	api.Post("/webhooks/whatsapp", srv.requireDB, srv.receiveWhatsAppWebhook)

	return app
}

func (s *Server) requireDB(c fiber.Ctx) error {
	if s.store == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"error": "database belum terhubung (DATABASE_URL kosong)",
		})
	}
	return c.Next()
}

func (s *Server) enrichChangeOrder(co *models.ChangeOrder, proj models.Project) {
	if co == nil {
		return
	}
	if co.ApprovalToken != nil && *co.ApprovalToken != "" {
		co.ApprovalURL = s.appBaseURL + "/approve/" + *co.ApprovalToken
		co.PDFURL = "/api/change-orders/" + itoa64(co.ID) + "/pdf?token=" + *co.ApprovalToken
		draft := ""
		if co.DraftedMessage != nil {
			draft = *co.DraftedMessage
		}
		co.WhatsAppURL = agent.BuildWhatsAppURL(proj.ClientWhatsApp, draft, co.ApprovalURL)
	} else if co.GateDecision == models.DecisionApprovedBill {
		co.PDFURL = "/api/change-orders/" + itoa64(co.ID) + "/pdf"
	}
}

func dbStatus(pool *pgxpool.Pool) string {
	if pool == nil {
		return "disabled"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		return "error"
	}
	return "ok"
}
