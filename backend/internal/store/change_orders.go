package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

// --- Client Messages & Agent Traces ---

func (s *Store) ListMessages(ctx context.Context, projectID int64) ([]models.ClientMessage, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, sender, channel, content, COALESCE(attachment_url, ''), COALESCE(attachment_key, ''),
		       classification, reasoning, external_msg_id, created_at
		FROM client_messages
		WHERE project_id = $1
		ORDER BY created_at ASC, id ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.ClientMessage, 0)
	for rows.Next() {
		var m models.ClientMessage
		if err := rows.Scan(&m.ID, &m.ProjectID, &m.Sender, &m.Channel, &m.Content, &m.AttachmentURL, &m.AttachmentKey, &m.Classification, &m.Reasoning, &m.ExternalMsgID, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) CreateMessage(ctx context.Context, projectID int64, sender, channel, content string, externalMsgID *string) (models.ClientMessage, error) {
	return s.CreateMessageWithAttachment(ctx, projectID, sender, channel, content, "", "", externalMsgID)
}

func (s *Store) CreateMessageWithAttachment(ctx context.Context, projectID int64, sender, channel, content, attachmentURL, attachmentKey string, externalMsgID *string) (models.ClientMessage, error) {
	var m models.ClientMessage
	err := s.pool.QueryRow(ctx, `
		INSERT INTO client_messages (project_id, sender, channel, content, attachment_url, attachment_key, external_msg_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, project_id, sender, channel, content, COALESCE(attachment_url, ''), COALESCE(attachment_key, ''), classification, reasoning, external_msg_id, created_at
	`, projectID, sender, channel, content, attachmentURL, attachmentKey, externalMsgID).Scan(
		&m.ID, &m.ProjectID, &m.Sender, &m.Channel, &m.Content,
		&m.AttachmentURL, &m.AttachmentKey, &m.Classification, &m.Reasoning, &m.ExternalMsgID, &m.CreatedAt,
	)
	return m, err
}

func (s *Store) UpdateMessageClassification(ctx context.Context, messageID int64, classification, reasoning string) (models.ClientMessage, error) {
	var m models.ClientMessage
	err := s.pool.QueryRow(ctx, `
		UPDATE client_messages
		SET classification = $2, reasoning = $3
		WHERE id = $1
		RETURNING id, project_id, sender, channel, content, COALESCE(attachment_url, ''), COALESCE(attachment_key, ''), classification, reasoning, external_msg_id, created_at
	`, messageID, classification, reasoning).Scan(
		&m.ID, &m.ProjectID, &m.Sender, &m.Channel, &m.Content,
		&m.AttachmentURL, &m.AttachmentKey, &m.Classification, &m.Reasoning, &m.ExternalMsgID, &m.CreatedAt,
	)
	return m, err
}

func (s *Store) CreateAgentTrace(ctx context.Context, projectID int64, messageID *int64, stepOrder int, toolName string, inputObj, outputObj any, status string, durationMS int) (models.AgentTrace, error) {
	inRaw, _ := json.Marshal(inputObj)
	outRaw, _ := json.Marshal(outputObj)

	var t models.AgentTrace
	err := s.pool.QueryRow(ctx, `
		INSERT INTO agent_traces (project_id, message_id, step_order, tool_name, input_json, output_json, status, duration_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, project_id, message_id, step_order, tool_name, input_json, output_json, status, duration_ms, created_at
	`, projectID, messageID, stepOrder, toolName, inRaw, outRaw, status, durationMS).Scan(
		&t.ID, &t.ProjectID, &t.MessageID, &t.StepOrder, &t.ToolName,
		&t.InputJSON, &t.OutputJSON, &t.Status, &t.DurationMS, &t.CreatedAt,
	)
	return t, err
}

func (s *Store) ListAgentTraces(ctx context.Context, projectID int64) ([]models.AgentTrace, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, project_id, message_id, step_order, tool_name, input_json, output_json, status, duration_ms, created_at
		FROM agent_traces
		WHERE project_id = $1
		ORDER BY created_at ASC, step_order ASC, id ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.AgentTrace, 0)
	for rows.Next() {
		var t models.AgentTrace
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.MessageID, &t.StepOrder, &t.ToolName, &t.InputJSON, &t.OutputJSON, &t.Status, &t.DurationMS, &t.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// --- Change Orders & Reminders ---

func (s *Store) CreateChangeOrder(ctx context.Context, co models.ChangeOrder) (models.ChangeOrder, error) {
	var deadlineArg *string
	if co.ProposedDeadline != nil && *co.ProposedDeadline != "" {
		deadlineArg = co.ProposedDeadline
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO change_orders (
			project_id, source_message_id, summary, complexity_tier,
			estimated_hours, additional_fee, proposed_deadline, tone, drafted_message, gate_decision
		)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, '')::date, $8, $9, 'pending')
		RETURNING `+changeOrderCols+`
	`,
		co.ProjectID, co.SourceMessageID, co.Summary, co.ComplexityTier,
		co.EstimatedHours, co.AdditionalFee, deadlineArg, co.Tone, co.DraftedMessage,
	)
	return scanChangeOrder(row)
}

func (s *Store) ListChangeOrdersByProject(ctx context.Context, projectID int64) ([]models.ChangeOrder, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+changeOrderCols+` FROM change_orders WHERE project_id = $1 ORDER BY created_at DESC, id DESC`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.ChangeOrder, 0)
	for rows.Next() {
		co, err := scanChangeOrder(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, co)
	}
	return out, rows.Err()
}

func (s *Store) GetChangeOrder(ctx context.Context, id int64) (models.ChangeOrder, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+changeOrderCols+` FROM change_orders WHERE id = $1`, id)
	co, err := scanChangeOrder(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return co, ErrNotFound
	}
	return co, err
}

func (s *Store) ApplyChangeOrderDecision(
	ctx context.Context,
	id int64,
	decision, tone, draftedMessage string,
	additionalFee *int64,
	proposedDeadline *string,
	docNumber, approvalToken *string,
) (models.ChangeOrder, error) {
	curr, err := s.GetChangeOrder(ctx, id)
	if err != nil {
		return models.ChangeOrder{}, err
	}
	fee := curr.AdditionalFee
	if additionalFee != nil && *additionalFee >= 0 {
		fee = *additionalFee
	}
	deadline := curr.ProposedDeadline
	if proposedDeadline != nil && *proposedDeadline != "" {
		deadline = proposedDeadline
	}

	// Pertahankan nomor dokumen & token jika sebelumnya sudah terbit
	if docNumber == nil {
		docNumber = curr.DocumentNumber
	}
	if approvalToken == nil {
		approvalToken = curr.ApprovalToken
	}

	row := s.pool.QueryRow(ctx, `
		UPDATE change_orders
		SET gate_decision = $2,
		    tone = NULLIF($3, ''),
		    drafted_message = $4,
		    additional_fee = $5,
		    proposed_deadline = COALESCE(NULLIF($6, '')::date, proposed_deadline),
		    document_number = $7,
		    approval_token = $8
		WHERE id = $1
		RETURNING `+changeOrderCols+`
	`, id, decision, tone, draftedMessage, fee, deadline, docNumber, approvalToken)
	return scanChangeOrder(row)
}

func (s *Store) CreateReminders(ctx context.Context, changeOrderID int64, items []models.Reminder) ([]models.Reminder, error) {
	// Bersihkan jadwal lama untuk change order ini agar idempotent
	if _, err := s.pool.Exec(ctx, `DELETE FROM reminders WHERE change_order_id = $1 AND status = 'scheduled'`, changeOrderID); err != nil {
		return nil, err
	}
	out := make([]models.Reminder, 0, len(items))
	for _, r := range items {
		var saved models.Reminder
		err := s.pool.QueryRow(ctx, `
			INSERT INTO reminders (change_order_id, scheduled_for, draft_message, status)
			VALUES ($1, $2, $3, 'scheduled')
			RETURNING id, change_order_id, scheduled_for, draft_message, status
		`, changeOrderID, r.ScheduledFor, r.DraftMessage).Scan(
			&saved.ID, &saved.ChangeOrderID, &saved.ScheduledFor, &saved.DraftMessage, &saved.Status,
		)
		if err != nil {
			return nil, err
		}
		out = append(out, saved)
	}
	return out, nil
}

func (s *Store) ListRemindersByProject(ctx context.Context, projectID int64) ([]models.Reminder, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.id, r.change_order_id, r.scheduled_for, r.draft_message, r.status
		FROM reminders r
		JOIN change_orders co ON co.id = r.change_order_id
		WHERE co.project_id = $1
		ORDER BY r.scheduled_for ASC, r.id ASC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.Reminder, 0)
	for rows.Next() {
		var r models.Reminder
		if err := rows.Scan(&r.ID, &r.ChangeOrderID, &r.ScheduledFor, &r.DraftMessage, &r.Status); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpdateReminderStatus(ctx context.Context, id int64, status string) (models.Reminder, error) {
	var r models.Reminder
	err := s.pool.QueryRow(ctx, `
		UPDATE reminders SET status = $2 WHERE id = $1
		RETURNING id, change_order_id, scheduled_for, draft_message, status
	`, id, status).Scan(&r.ID, &r.ChangeOrderID, &r.ScheduledFor, &r.DraftMessage, &r.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

func (s *Store) GetChangeOrderByToken(ctx context.Context, token string) (models.ChangeOrder, models.Project, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT `+changeOrderCols+`
		FROM change_orders
		WHERE approval_token = $1 AND gate_decision = 'approved_to_bill'
	`, token)
	co, err := scanChangeOrder(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ChangeOrder{}, models.Project{}, ErrNotFound
		}
		return models.ChangeOrder{}, models.Project{}, err
	}
	proj, err := s.GetProjectByIDOrSlug(ctx, fmt.Sprintf("%d", co.ProjectID))
	if err != nil {
		return models.ChangeOrder{}, models.Project{}, err
	}
	return co, proj, nil
}

func (s *Store) SubmitPublicApproval(ctx context.Context, token, status, note string) (models.ChangeOrder, models.Project, error) {
	co, proj, err := s.GetChangeOrderByToken(ctx, token)
	if err != nil {
		return models.ChangeOrder{}, models.Project{}, err
	}
	// Idempotent jika sudah direspons dengan status sama
	if co.ClientStatus == status && co.ClientRespondedAt != nil {
		return co, proj, nil
	}

	row := s.pool.QueryRow(ctx, `
		UPDATE change_orders
		SET client_status = $2,
		    client_note = NULLIF($3, ''),
		    client_responded_at = now()
		WHERE id = $1
		RETURNING `+changeOrderCols+`
	`, co.ID, status, note)
	updated, err := scanChangeOrder(row)
	return updated, proj, err
}

const changeOrderCols = `
	id, project_id, source_message_id, document_number, summary, complexity_tier,
	COALESCE(estimated_hours, 0), COALESCE(additional_fee, 0), proposed_deadline,
	tone, drafted_message, gate_decision, approval_token, client_status, client_note,
	client_responded_at, created_at
`

func scanChangeOrder(row pgx.Row) (models.ChangeOrder, error) {
	var co models.ChangeOrder
	var propDeadline *time.Time
	err := row.Scan(
		&co.ID, &co.ProjectID, &co.SourceMessageID, &co.DocumentNumber, &co.Summary, &co.ComplexityTier,
		&co.EstimatedHours, &co.AdditionalFee, &propDeadline,
		&co.Tone, &co.DraftedMessage, &co.GateDecision, &co.ApprovalToken, &co.ClientStatus, &co.ClientNote,
		&co.ClientRespondedAt, &co.CreatedAt,
	)
	if err != nil {
		return co, err
	}
	co.ProposedDeadline = formatDatePtr(propDeadline)
	return co, nil
}
