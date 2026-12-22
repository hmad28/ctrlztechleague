package httpapi

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/hmad28/ctrlztechleague/backend/internal/agent"
	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/hmad28/ctrlztechleague/backend/internal/pdf"
	"github.com/hmad28/ctrlztechleague/backend/internal/store"
)

func (s *Server) decideChangeOrder(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id change order tidak valid"})
	}

	var body struct {
		Decision         string  `json:"decision"` // approved_to_bill | waived_goodwill | clarify
		Tone             string  `json:"tone"`     // warm | neutral | firm
		DraftedMessage   string  `json:"drafted_message"`
		AdditionalFee    *int64  `json:"additional_fee"`
		ProposedDeadline *string `json:"proposed_deadline"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload keputusan tidak valid"})
	}

	if body.Decision != models.DecisionApprovedBill &&
		body.Decision != models.DecisionWaivedGoodwill &&
		body.Decision != models.DecisionClarify {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "decision harus approved_to_bill, waived_goodwill, atau clarify"})
	}

	ctx := c.Context()
	curr, err := s.store.GetChangeOrder(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "change order tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	proj, err := s.store.GetProjectByIDOrSlug(ctx, itoa64(curr.ProjectID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	tone := strings.TrimSpace(body.Tone)
	if tone == "" {
		tone = "warm"
	}
	drafted := strings.TrimSpace(body.DraftedMessage)
	if drafted == "" {
		fee := curr.AdditionalFee
		if body.AdditionalFee != nil {
			fee = *body.AdditionalFee
		}
		dl := ""
		if body.ProposedDeadline != nil && *body.ProposedDeadline != "" {
			dl = *body.ProposedDeadline
		} else if curr.ProposedDeadline != nil {
			dl = *curr.ProposedDeadline
		}
		drafts := agent.DraftMessagesByTone(proj, curr.Summary, fee, dl, models.ClassOutOfScope)
		switch body.Decision {
		case models.DecisionWaivedGoodwill:
			drafted = drafts["goodwill"]
		case models.DecisionClarify:
			drafted = drafts["clarify"]
		default:
			if d, ok := drafts[tone]; ok {
				drafted = d
			} else {
				drafted = drafts["warm"]
			}
		}
	}

	var docNumPtr, tokenPtr *string
	if body.Decision == models.DecisionApprovedBill {
		docNum := agent.BuildDocumentNumber(curr.ID, time.Now())
		if curr.DocumentNumber != nil && *curr.DocumentNumber != "" {
			docNum = *curr.DocumentNumber
		}
		tok := ""
		if curr.ApprovalToken != nil && *curr.ApprovalToken != "" {
			tok = *curr.ApprovalToken
		} else {
			tok, err = agent.GenerateToken()
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}
		docNumPtr = &docNum
		tokenPtr = &tok
	}

	updated, err := s.store.ApplyChangeOrderDecision(
		ctx, curr.ID, body.Decision, tone, drafted,
		body.AdditionalFee, body.ProposedDeadline, docNumPtr, tokenPtr,
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	s.enrichChangeOrder(&updated, proj)

	traces := make([]models.AgentTrace, 0, 3)
	var reminders []models.Reminder

	if body.Decision == models.DecisionApprovedBill {
		// Tool 5: generate_change_order_pdf (terkunci Approval Gate)
		trPDF, _ := s.store.CreateAgentTrace(ctx, proj.ID, updated.SourceMessageID, 5, "generate_change_order_pdf",
			map[string]any{"change_order_id": updated.ID, "additional_fee": updated.AdditionalFee, "proposed_deadline": updated.ProposedDeadline},
			map[string]any{"document_number": updated.DocumentNumber, "pdf_url": updated.PDFURL, "render_mode": "on_demand_maroto"},
			"DONE", 15,
		)
		traces = append(traces, trPDF)

		// Tool 6: create_approval_link
		trLink, _ := s.store.CreateAgentTrace(ctx, proj.ID, updated.SourceMessageID, 6, "create_approval_link",
			map[string]any{"change_order_id": updated.ID},
			map[string]any{"approval_url": updated.ApprovalURL, "whatsapp_url": updated.WhatsAppURL},
			"DONE", 5,
		)
		traces = append(traces, trLink)

		// Tool 7: schedule_reminder (H+1, H+3, H+7)
		docStr := ""
		if updated.DocumentNumber != nil {
			docStr = *updated.DocumentNumber
		}
		remItems := agent.BuildReminders(updated.ID, proj, updated.AdditionalFee, docStr, updated.ApprovalURL, time.Now())
		reminders, err = s.store.CreateReminders(ctx, updated.ID, remItems)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		trRem, _ := s.store.CreateAgentTrace(ctx, proj.ID, updated.SourceMessageID, 7, "schedule_reminder",
			map[string]any{"change_order_id": updated.ID, "cadence": []string{"H+1", "H+3", "H+7"}},
			map[string]any{"scheduled_count": len(reminders)},
			"DONE", 4,
		)
		traces = append(traces, trRem)

		_ = s.store.CreateNotification(
			ctx, &proj.ID, &updated.ID, "reminder_due",
			fmt.Sprintf("Change Order %s siap dikirim", docStr),
			fmt.Sprintf("Jadwal pengingat H+1, H+3, H+7 disiapkan. Kirim link persetujuan ke %s via WhatsApp.", proj.ClientName),
		)
	} else {
		trGate, _ := s.store.CreateAgentTrace(ctx, proj.ID, updated.SourceMessageID, 5, "approval_gate",
			map[string]any{"change_order_id": updated.ID, "decision": body.Decision},
			map[string]any{"status": "COMPLETED_BY_HUMAN", "invoice_issued": false},
			"DONE", 2,
		)
		traces = append(traces, trGate)
	}

	return c.JSON(fiber.Map{
		"change_order": updated,
		"reminders":    reminders,
		"agent_traces": traces,
	})
}

func (s *Server) downloadChangeOrderPDF(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id change order tidak valid"})
	}
	ctx := c.Context()
	co, err := s.store.GetChangeOrder(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "change order tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if co.GateDecision != models.DecisionApprovedBill {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"error": "PDF Change Order hanya dapat diterbitkan setelah disetujui freelancer pada Approval Gate",
		})
	}
	token := strings.TrimSpace(c.Query("token"))
	if token == "" || co.ApprovalToken == nil || *co.ApprovalToken != token {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "token persetujuan wajib dan harus valid"})
	}

	proj, err := s.store.GetProjectByIDOrSlug(ctx, itoa64(co.ProjectID))
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	profile, err := s.store.GetDefaultProfile(ctx)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	pdfBytes, err := pdf.RenderChangeOrderPDF(profile, proj, co)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "gagal merender PDF: " + err.Error()})
	}

	filename := "change-order.pdf"
	if co.DocumentNumber != nil && *co.DocumentNumber != "" {
		filename = *co.DocumentNumber + ".pdf"
	}
	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	return c.Send(pdfBytes)
}

func (s *Server) getPublicApproval(c fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("token"))
	if token == "" {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "tautan tidak valid"})
	}
	ctx := c.Context()
	co, proj, err := s.store.GetChangeOrderByToken(ctx, token)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "dokumen change order tidak ditemukan atau belum disetujui"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	profile, _ := s.store.GetDefaultProfile(ctx)

	docNum := ""
	if co.DocumentNumber != nil {
		docNum = *co.DocumentNumber
	}

	view := models.PublicApprovalView{
		StudioName:        profile.StudioName,
		OwnerName:         profile.OwnerName,
		PaymentTerms:      profile.PaymentTerms,
		DocumentNumber:    docNum,
		IssuedAt:          co.CreatedAt,
		ProjectTitle:      proj.Title,
		ClientName:        proj.ClientName,
		RevisionQuota:     proj.RevisionQuota,
		RevisionsUsed:     proj.RevisionsUsed,
		InitialDeadline:   proj.InitialDeadline,
		Deliverables:      proj.Deliverables,
		Summary:           co.Summary,
		ComplexityTier:    co.ComplexityTier,
		EstimatedHours:    co.EstimatedHours,
		AdditionalFee:     co.AdditionalFee,
		ProposedDeadline:  co.ProposedDeadline,
		ClientStatus:      co.ClientStatus,
		ClientNote:        co.ClientNote,
		ClientRespondedAt: co.ClientRespondedAt,
		PDFURL:            "/api/change-orders/" + itoa64(co.ID) + "/pdf?token=" + token,
	}
	return c.JSON(view)
}

func (s *Server) submitPublicApproval(c fiber.Ctx) error {
	token := strings.TrimSpace(c.Params("token"))
	var body struct {
		Status string `json:"status"` // accepted | declined
		Note   string `json:"note"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload persetujuan tidak valid"})
	}
	if body.Status != "accepted" && body.Status != "declined" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "status harus accepted atau declined"})
	}

	ctx := c.Context()
	co, proj, err := s.store.SubmitPublicApproval(ctx, token, body.Status, strings.TrimSpace(body.Note))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "dokumen change order tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	docNum := ""
	if co.DocumentNumber != nil {
		docNum = *co.DocumentNumber
	}
	title := fmt.Sprintf("%s menyetujui %s (%s)", proj.ClientName, docNum, agent.FormatIDR(co.AdditionalFee))
	if body.Status == "declined" {
		title = fmt.Sprintf("%s meminta diskusi ulang untuk %s", proj.ClientName, docNum)
	}
	_ = s.store.CreateNotification(
		ctx, &proj.ID, &co.ID, "client_response",
		title,
		fallbackStr(body.Note, "Respons klien tercatat melalui halaman persetujuan publik."),
	)

	return c.JSON(fiber.Map{
		"client_status":       co.ClientStatus,
		"client_note":         co.ClientNote,
		"client_responded_at": co.ClientRespondedAt,
		"document_number":     docNum,
	})
}

func (s *Server) updateReminderStatus(c fiber.Ctx) error {
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id reminder tidak valid"})
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "payload reminder tidak valid"})
	}
	if body.Status != "scheduled" && body.Status != "sent_approved" && body.Status != "cancelled" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "status reminder tidak valid"})
	}
	r, err := s.store.UpdateReminderStatus(c.Context(), id, body.Status)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "reminder tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(r)
}
