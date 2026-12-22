package httpapi

import (
	"embed"
	"runtime"
	"strings"

	"github.com/gofiber/fiber/v3"
)

//go:embed docs_assets/*
var docsAssets embed.FS

func (s *Server) rootIndex(c fiber.Ctx) error {
	base := requestBaseURL(c)
	return c.JSON(fiber.Map{
		"Application":     "TAKARIN_BACKEND_API",
		"Team":            "ctrlz (Tech League 2026)",
		"Go Version":      runtime.Version(),
		"Framework":       "Go Fiber v3",
		"Status":          "ok",
		"Database":        dbStatus(s.pool),
		"AI Agent":        agentStatus(s),
		"Object Storage":  storageStatus(s),
		"Documentation":   base + "/docs",
		"Endpoint Docs":   base + "/docs/endpoints",
		"OpenAPI Spec":    base + "/docs/openapi.json",
		"Database Schema": base + "/docs/schema",
		"Health Check":    base + "/api/health",
		"Demo Workspace":  base + "/api/projects/demo-video-editor",
		"Frontend App":    s.appBaseURL,
		"Dev Note":        "jika kamu adalah seorang developer yg baru membaca ini, maka janganlah tertanam satu sesalpun dihatimu, ini adalah kode yang developer sebelumnya sendiri tidak tahu bagaimana dia bisa berjalan dan bagaimana dia bisa tiba tiba error",
	})
}

func (s *Server) docsPage(c fiber.Ctx) error {
	data, err := docsAssets.ReadFile("docs_assets/docs.html")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Send(data)
}

func (s *Server) openAPISpec(c fiber.Ctx) error {
	data, err := docsAssets.ReadFile("docs_assets/openapi.json")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("Content-Type", "application/json; charset=utf-8")
	return c.Send(data)
}

func (s *Server) schemaPage(c fiber.Ctx) error {
	data, err := docsAssets.ReadFile("docs_assets/schema.html")
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
	}
	c.Set("Content-Type", "text/html; charset=utf-8")
	return c.Send(data)
}

func (s *Server) endpointsIndex(c fiber.Ctx) error {
	base := requestBaseURL(c)
	return c.JSON(fiber.Map{
		"base_url": base,
		"groups": []fiber.Map{
			{
				"name": "System & Docs",
				"endpoints": []string{
					"GET /",
					"GET /docs",
					"GET /docs/openapi.json",
					"GET /docs/endpoints",
					"GET /docs/schema",
					"GET /api/health",
				},
			},
			{
				"name": "Auth Demo, Profile & Rate Cards",
				"endpoints": []string{
					"POST /api/auth/demo-login",
					"POST /api/auth/login",
					"GET /api/profile",
					"PUT /api/profile",
					"GET /api/rate-cards",
					"POST /api/rate-cards",
					"PUT /api/rate-cards/:id",
					"DELETE /api/rate-cards/:id",
					"POST /api/rate-cards/reset",
				},
			},
			{
				"name": "Projects, Chat Monitor & 7 Tools Agen",
				"endpoints": []string{
					"GET /api/projects",
					"POST /api/projects/extract-scope",
					"POST /api/projects",
					"GET /api/projects/:id",
					"PATCH /api/projects/:id",
					"DELETE /api/projects/:id",
					"POST /api/projects/:id/reset-demo",
					"POST /api/projects/:id/messages",
				},
			},
			{
				"name": "Approval Gate, PDF & Public Client",
				"endpoints": []string{
					"POST /api/change-orders/:id/decision",
					"GET /api/change-orders/:id/pdf",
					"PATCH /api/reminders/:id",
					"GET /api/public/approve/:token",
					"POST /api/public/approve/:token",
				},
			},
			{
				"name": "Notifications, Media R2 & WhatsApp Webhook",
				"endpoints": []string{
					"GET /api/notifications",
					"POST /api/notifications/read",
					"POST /api/uploads/profile",
					"POST /api/projects/:id/attachments",
					"GET /api/media",
					"DELETE /api/media/:id",
					"GET /api/webhooks/whatsapp",
					"POST /api/webhooks/whatsapp",
				},
			},
		},
	})
}

func storageStatus(s *Server) string {
	if s.storage != nil && s.storage.Enabled() {
		return "cloudflare_r2 (" + s.storage.Bucket() + ")"
	}
	return "not_configured"
}

func requestBaseURL(c fiber.Ctx) string {
	proto := c.Get("X-Forwarded-Proto")
	if proto == "" {
		proto = c.Protocol()
	}
	host := c.Get("X-Forwarded-Host")
	if host == "" {
		host = c.Host()
	}
	if host == "" {
		return ""
	}
	return strings.TrimRight(proto+"://"+host, "/")
}

func agentStatus(s *Server) string {
	if s.agent != nil && s.agent.HasLLM() {
		return "gemini"
	}
	return "fallback_deterministic"
}
