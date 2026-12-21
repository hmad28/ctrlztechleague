package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"

	"github.com/gofiber/fiber/v3"
)

func (s *Server) verifyWhatsAppWebhook(c fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && s.whatsappVerifyToken != "" && token == s.whatsappVerifyToken {
		return c.Status(fiber.StatusOK).SendString(challenge)
	}
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "verifikasi webhook gagal"})
}

func (s *Server) receiveWhatsAppWebhook(c fiber.Ctx) error {
	rawBody := c.Body()
	if s.whatsappAppSecret != "" {
		sigHeader := c.Get("X-Hub-Signature-256")
		if !verifyHubSignature(s.whatsappAppSecret, rawBody, sigHeader) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "signature tidak valid"})
		}
	}

	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						ID   string `json:"id"`
						From string `json:"from"`
						Type string `json:"type"`
						Text struct {
							Body string `json:"body"`
						} `json:"text"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload webhook tidak valid"})
	}

	processed := 0
	for _, entry := range payload.Entry {
		for _, ch := range entry.Changes {
			for _, m := range ch.Value.Messages {
				if m.Type != "text" || strings.TrimSpace(m.Text.Body) == "" {
					continue
				}
				proj, err := s.store.FindProjectByClientWhatsApp(c.Context(), m.From)
				if err != nil {
					continue
				}
				extID := m.ID
				// Prinsip Approval Gate: hanya simpan & analisis, DILARANG auto-reply ke WhatsApp
				if _, err := s.runMessagePipeline(c.Context(), proj, "client", "wa_cloud_api", m.Text.Body, &extID); err == nil {
					processed++
				}
			}
		}
	}

	return c.JSON(fiber.Map{"received": true, "processed": processed})
}

func verifyHubSignature(secret string, body []byte, header string) bool {
	if !strings.HasPrefix(header, "sha256=") {
		return false
	}
	gotHex := strings.TrimPrefix(header, "sha256=")
	got, err := hex.DecodeString(gotHex)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(got, mac.Sum(nil))
}
