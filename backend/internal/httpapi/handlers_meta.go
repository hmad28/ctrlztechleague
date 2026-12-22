package httpapi

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
)

func (s *Server) demoLogin(c fiber.Ctx) error {
	profile, err := s.store.GetDefaultProfile(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"mode":          "demo",
		"authenticated": true,
		"profile":       profile,
	})
}

func (s *Server) login(c fiber.Ctx) error {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if len(c.Body()) > 0 {
		if err := c.Bind().Body(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload login tidak valid"})
		}
	}
	profile, err := s.store.GetDefaultProfile(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"mode":          "demo",
		"authenticated": true,
		"email":         strings.TrimSpace(body.Email),
		"profile":       profile,
	})
}

func (s *Server) getProfile(c fiber.Ctx) error {
	profile, err := s.store.GetDefaultProfile(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(profile)
}

func (s *Server) updateProfile(c fiber.Ctx) error {
	var body models.StudioProfile
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload profil tidak valid"})
	}
	if strings.TrimSpace(body.StudioName) == "" || strings.TrimSpace(body.OwnerName) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "studio_name dan owner_name wajib diisi"})
	}
	updated, err := s.store.UpdateDefaultProfile(c.Context(), body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(updated)
}

func (s *Server) listRateCards(c fiber.Ctx) error {
	items, err := s.store.ListRateCards(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rate_cards": items})
}

type rateCardPayload struct {
	ServiceName string           `json:"service_name"`
	PricingMode string           `json:"pricing_mode"`
	Rules       models.RateRules `json:"rules"`
	IsDefault   bool             `json:"is_default"`
}

func (s *Server) createRateCard(c fiber.Ctx) error {
	var body rateCardPayload
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload rate card tidak valid"})
	}
	body.ServiceName = strings.TrimSpace(body.ServiceName)
	if body.ServiceName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "service_name wajib diisi"})
	}
	if body.PricingMode == "" {
		body.PricingMode = models.PricingComplexityPercent
	}
	if !validPricingMode(body.PricingMode) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "pricing_mode tidak dikenal"})
	}
	rc, err := s.store.CreateRateCard(c.Context(), body.ServiceName, body.PricingMode, body.Rules, body.IsDefault)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(rc)
}

func (s *Server) updateRateCard(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id rate card tidak valid"})
	}
	var body rateCardPayload
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload rate card tidak valid"})
	}
	body.ServiceName = strings.TrimSpace(body.ServiceName)
	if body.ServiceName == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "service_name wajib diisi"})
	}
	if !validPricingMode(body.PricingMode) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "pricing_mode tidak dikenal"})
	}
	rc, err := s.store.UpdateRateCard(c.Context(), id, body.ServiceName, body.PricingMode, body.Rules, body.IsDefault)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "rate card tidak ditemukan"})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(rc)
}

func (s *Server) deleteRateCard(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id rate card tidak valid"})
	}
	if err := s.store.DeleteRateCard(c.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "rate card tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"deleted": true})
}

func (s *Server) resetRateCards(c fiber.Ctx) error {
	items, err := s.store.ResetDefaultRateCards(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"rate_cards": items})
}

func (s *Server) listNotifications(c fiber.Ctx) error {
	unreadOnly := c.Query("unread") == "true"
	items, unreadCount, err := s.store.ListNotifications(c.Context(), unreadOnly)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{
		"notifications": items,
		"unread_count":  unreadCount,
	})
}

func (s *Server) markNotificationsRead(c fiber.Ctx) error {
	var body struct {
		ID *int64 `json:"id"`
	}
	_ = c.Bind().Body(&body)
	if err := s.store.MarkNotificationsRead(c.Context(), body.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func validPricingMode(mode string) bool {
	return mode == models.PricingComplexityPercent ||
		mode == models.PricingComplexityFlat ||
		mode == models.PricingEffortRate
}
