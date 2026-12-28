package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(ctx context.Context, pool *pgxpool.Pool) (*PostgresStore, error) {
	ps := &PostgresStore{pool: pool}
	if err := ps.seedIfEmpty(ctx); err != nil {
		return nil, err
	}
	return ps, nil
}

func (p *PostgresStore) Mode() string { return "postgres" }

func (p *PostgresStore) seedIfEmpty(ctx context.Context) error {
	var count int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects`).Scan(&count); err != nil {
		return fmt.Errorf("check projects count: %w", err)
	}
	seed := BuildDemoSeed()

	_, _ = p.pool.Exec(ctx, `
		INSERT INTO workspace_settings (id, full_name, studio_name, email, whatsapp_business, timezone, default_payment_terms, google_calendar_connected)
		VALUES (1, $1, $2, $3, $4, $5, $6, false)
		ON CONFLICT (id) DO NOTHING
	`, seed.Settings.FullName, seed.Settings.StudioName, seed.Settings.Email, seed.Settings.WhatsAppBusiness, seed.Settings.Timezone, seed.Settings.DefaultPaymentTerms)

	_, _ = p.pool.Exec(ctx, `
		INSERT INTO users (full_name, studio_name, email, password_hash, is_demo)
		VALUES ($1, $2, $3, 'demo', true)
		ON CONFLICT (email) DO NOTHING
	`, seed.DemoUser.FullName, seed.DemoUser.StudioName, seed.DemoUser.Email)

	var rcCount int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM rate_cards`).Scan(&rcCount); err == nil && rcCount == 0 {
		for _, rc := range seed.RateCards {
			rj, _ := json.Marshal(rc.Rules)
			_, _ = p.pool.Exec(ctx, `
				INSERT INTO rate_cards (service_name, pricing_mode, rules_json, is_default)
				VALUES ($1, $2, $3, $4)
			`, rc.ServiceName, rc.PricingMode, rj, rc.IsDefault)
		}
	}

	var slotCount int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM calendar_slots`).Scan(&slotCount); err == nil && slotCount == 0 {
		for _, s := range seed.CalendarSlots {
			_, _ = p.pool.Exec(ctx, `
				INSERT INTO calendar_slots (title, start_date, end_date, source)
				VALUES ($1, $2, $3, $4)
			`, s.Title, s.StartDate, s.EndDate, s.Source)
		}
	}

	projMap := map[int64]int64{}
	if count > 0 {
		// Map existing projects by slug so upgraded DBs receive missing demo COs and traces.
		pRows, err := p.pool.Query(ctx, `SELECT id, COALESCE(slug,'') FROM projects`)
		if err == nil {
			defer pRows.Close()
			for pRows.Next() {
				var id int64
				var slug string
				if pRows.Scan(&id, &slug) == nil && slug != "" {
					for _, orig := range seed.Projects {
						if orig.Slug == slug {
							projMap[orig.ID] = id
						}
					}
				}
			}
		}
	} else {
		rcMap := map[int64]int64{}
		rows, err := p.pool.Query(ctx, `SELECT id, service_name FROM rate_cards ORDER BY id ASC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var id int64
				var name string
				if rows.Scan(&id, &name) == nil {
					for _, orig := range seed.RateCards {
						if orig.ServiceName == name {
							rcMap[orig.ID] = id
						}
					}
				}
			}
		}

		for _, proj := range seed.Projects {
			var rcID *int64
			if proj.RateCardID != nil {
				if mapped, ok := rcMap[*proj.RateCardID]; ok {
					m := mapped
					rcID = &m
				}
			}
			delivJ, _ := json.Marshal(proj.Deliverables)
			exclJ, _ := json.Marshal(proj.Exclusions)
			rulesJ, _ := json.Marshal(proj.RateRules)
			var newID int64
			err := p.pool.QueryRow(ctx, `
				INSERT INTO projects (slug, rate_card_id, title, client_name, client_whatsapp, category, raw_brief, deliverables_json, exclusions_json, revision_quota, revisions_used, pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
				ON CONFLICT (slug) DO NOTHING
				RETURNING id
			`, proj.Slug, rcID, proj.Title, proj.ClientName, proj.ClientWhatsApp, proj.Category, proj.RawBrief, delivJ, exclJ, proj.RevisionQuota, proj.RevisionsUsed, proj.PricingMode, rulesJ, proj.HourlyRate, proj.InitialDeadline, proj.ContractValue, proj.Status).Scan(&newID)
			if err == nil {
				projMap[proj.ID] = newID
			}
		}
	}

	var coCount int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM change_orders`).Scan(&coCount); err == nil && coCount == 0 {
		msgMap := map[int64]int64{}
		for _, msg := range seed.Messages {
			pid := projMap[msg.ProjectID]
			if pid == 0 {
				continue
			}
			var existingID int64
			if p.pool.QueryRow(ctx, `SELECT id FROM client_messages WHERE project_id = $1 AND content = $2 LIMIT 1`, pid, msg.Content).Scan(&existingID) == nil {
				msgMap[msg.ID] = existingID
				continue
			}
			var newID int64
			err := p.pool.QueryRow(ctx, `
				INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7)
				RETURNING id
			`, pid, msg.Sender, msg.Channel, msg.Content, msg.Classification, msg.Reasoning, msg.CreatedAt).Scan(&newID)
			if err == nil {
				msgMap[msg.ID] = newID
			}
		}

		coMap := map[int64]int64{}
		for _, co := range seed.ChangeOrders {
			pid := projMap[co.ProjectID]
			if pid == 0 {
				continue
			}
			var smID *int64
			if co.SourceMessageID != nil {
				if m, ok := msgMap[*co.SourceMessageID]; ok {
					smID = &m
				}
			}
			var newID int64
			err := p.pool.QueryRow(ctx, `
				INSERT INTO change_orders (project_id, source_message_id, document_number, summary, complexity_tier, estimated_hours, additional_fee, proposed_deadline, tone, drafted_message, gate_decision, approval_token, client_status, client_note, client_responded_at, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
				ON CONFLICT (document_number) DO NOTHING
				RETURNING id
			`, pid, smID, co.DocumentNumber, co.Summary, co.ComplexityTier, co.EstimatedHours, co.AdditionalFee, co.ProposedDeadline, co.Tone, co.DraftedMessage, co.GateDecision, co.ApprovalToken, co.ClientStatus, co.ClientNote, co.ClientRespondedAt, co.CreatedAt).Scan(&newID)
			if err == nil {
				coMap[co.ID] = newID
			}
		}

		var traceCount int
		if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM agent_traces`).Scan(&traceCount); err == nil && traceCount == 0 {
			for _, tr := range seed.Traces {
				pid := projMap[tr.ProjectID]
				if pid == 0 {
					continue
				}
				var mID *int64
				if tr.MessageID != nil {
					if m, ok := msgMap[*tr.MessageID]; ok {
						mID = &m
					}
				}
				inJ, _ := json.Marshal(tr.Input)
				outJ, _ := json.Marshal(tr.Output)
				_, _ = p.pool.Exec(ctx, `
					INSERT INTO agent_traces (project_id, message_id, step_order, tool_name, input_json, output_json, status, duration_ms, created_at)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
				`, pid, mID, tr.StepOrder, tr.ToolName, inJ, outJ, tr.Status, tr.Duration, tr.CreatedAt)
			}
		}

		for _, rem := range seed.Reminders {
			cid := coMap[rem.ChangeOrderID]
			if cid == 0 {
				continue
			}
			_, _ = p.pool.Exec(ctx, `
				INSERT INTO reminders (change_order_id, scheduled_for, draft_message, status)
				VALUES ($1,$2,$3,$4)
			`, cid, rem.ScheduledFor, rem.DraftMessage, rem.Status)
		}
	}

	var notifCount int
	if err := p.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications`).Scan(&notifCount); err == nil && notifCount == 0 {
		for _, n := range seed.Notifications {
			var pid *int64
			if n.ProjectID != nil {
				if m, ok := projMap[*n.ProjectID]; ok {
					pid = &m
				}
			}
			_, _ = p.pool.Exec(ctx, `
				INSERT INTO notifications (project_id, title, body, kind, action_label, action_href, is_read, created_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			`, pid, n.Title, n.Body, n.Kind, n.ActionLabel, n.ActionHref, n.IsRead, n.CreatedAt)
		}
	}

	return nil
}

func (p *PostgresStore) GetDashboardSummary(ctx context.Context) (models.DashboardSummary, error) {
	projects, err := p.ListProjects(ctx)
	if err != nil {
		return models.DashboardSummary{}, err
	}
	var sum models.DashboardSummary
	var totalQuota, totalUsed int
	sum.Projects = projects
	for _, cp := range projects {
		sum.ActiveProjects++
		sum.OutOfScopeItems += cp.OutOfScopeCount
		sum.RevenueProtected += cp.ProtectedRevenue
		if cp.DashboardStatus == "needs_approval" {
			sum.PendingProjects++
		} else {
			sum.SafeProjects++
		}
		totalQuota += cp.RevisionQuota
		totalUsed += cp.RevisionsUsed
	}
	if totalQuota > 0 {
		sum.ScopeUtilization = float64(totalUsed) / float64(totalQuota) * 100
		if sum.ScopeUtilization > 100 {
			sum.ScopeUtilization = 100
		}
	}

	rows, err := p.pool.Query(ctx, `
		SELECT co.id, co.project_id, pr.title, pr.client_name, co.source_message_id, COALESCE(co.document_number,''),
		       co.summary, COALESCE(co.complexity_tier,'moderate'), COALESCE(co.estimated_hours,0), COALESCE(co.additional_fee,0),
		       COALESCE(to_char(co.proposed_deadline,'YYYY-MM-DD'),''), COALESCE(co.tone,'warm'), COALESCE(co.drafted_message,''),
		       co.gate_decision, COALESCE(co.approval_token,''), co.client_status, COALESCE(co.client_note,''),
		       co.client_responded_at, co.created_at
		FROM change_orders co
		JOIN projects pr ON pr.id = co.project_id
		ORDER BY co.created_at DESC
		LIMIT 20
	`)
	if err != nil {
		return sum, err
	}
	defer rows.Close()
	sum.RecentCOs = []models.ChangeOrder{}
	for rows.Next() {
		var co models.ChangeOrder
		if err := rows.Scan(&co.ID, &co.ProjectID, &co.ProjectTitle, &co.ClientName, &co.SourceMessageID, &co.DocumentNumber,
			&co.Summary, &co.ComplexityTier, &co.EstimatedHours, &co.AdditionalFee,
			&co.ProposedDeadline, &co.Tone, &co.DraftedMessage,
			&co.GateDecision, &co.ApprovalToken, &co.ClientStatus, &co.ClientNote,
			&co.ClientRespondedAt, &co.CreatedAt); err != nil {
			continue
		}
		if co.GateDecision == "approved_to_bill" && co.ClientStatus == "accepted" {
			sum.ApprovedCOs++
		} else if co.ClientStatus == "waiting" {
			sum.WaitingClientCOs++
		}
		sum.RecentCOs = append(sum.RecentCOs, co)
	}
	return sum, nil
}

func (p *PostgresStore) ListProjects(ctx context.Context) ([]models.Project, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT pr.id, COALESCE(pr.slug,''), pr.rate_card_id, COALESCE(rc.service_name,''), pr.title, pr.client_name,
		       COALESCE(pr.client_whatsapp,''), COALESCE(pr.category,''), pr.raw_brief,
		       pr.deliverables_json, COALESCE(pr.exclusions_json,'[]'::jsonb), pr.revision_quota, pr.revisions_used,
		       COALESCE(pr.pricing_mode,'complexity_percent'), COALESCE(pr.rate_rules_json,'{}'::jsonb), pr.hourly_rate,
		       COALESCE(to_char(pr.initial_deadline,'YYYY-MM-DD'),''), pr.contract_value, pr.status, pr.created_at,
		       (SELECT COUNT(*) FROM client_messages m WHERE m.project_id = pr.id AND m.classification IN ('OUT_OF_SCOPE','GRAY_AREA')),
		       (SELECT COALESCE(SUM(c.additional_fee),0) FROM change_orders c WHERE c.project_id = pr.id AND c.gate_decision = 'pending'),
		       (SELECT COALESCE(SUM(c.additional_fee),0) FROM change_orders c WHERE c.project_id = pr.id AND c.gate_decision = 'approved_to_bill' AND c.client_status = 'accepted'),
		       EXISTS (SELECT 1 FROM change_orders c WHERE c.project_id = pr.id AND c.gate_decision = 'pending')
		FROM projects pr
		LEFT JOIN rate_cards rc ON rc.id = pr.rate_card_id
		ORDER BY pr.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Project{}
	for rows.Next() {
		var proj models.Project
		var delivB, exclB, rulesB []byte
		var hasPending bool
		if err := rows.Scan(&proj.ID, &proj.Slug, &proj.RateCardID, &proj.RateCardName, &proj.Title, &proj.ClientName,
			&proj.ClientWhatsApp, &proj.Category, &proj.RawBrief, &delivB, &exclB, &proj.RevisionQuota, &proj.RevisionsUsed,
			&proj.PricingMode, &rulesB, &proj.HourlyRate, &proj.InitialDeadline, &proj.ContractValue, &proj.Status, &proj.CreatedAt,
			&proj.OutOfScopeCount, &proj.PendingFee, &proj.ProtectedRevenue, &hasPending); err != nil {
			continue
		}
		_ = json.Unmarshal(delivB, &proj.Deliverables)
		_ = json.Unmarshal(exclB, &proj.Exclusions)
		_ = json.Unmarshal(rulesB, &proj.RateRules)
		if proj.Deliverables == nil {
			proj.Deliverables = []string{}
		}
		if proj.Exclusions == nil {
			proj.Exclusions = []string{}
		}
		if hasPending {
			proj.DashboardStatus = "needs_approval"
		} else {
			proj.DashboardStatus = "safe"
		}
		out = append(out, proj)
	}
	return out, nil
}

func (p *PostgresStore) GetProject(ctx context.Context, idOrSlug string) (models.ProjectDetail, error) {
	projects, err := p.ListProjects(ctx)
	if err != nil {
		return models.ProjectDetail{}, err
	}
	var target *models.Project
	if id, err := strconv.ParseInt(idOrSlug, 10, 64); err == nil {
		for i := range projects {
			if projects[i].ID == id {
				target = &projects[i]
				break
			}
		}
	}
	if target == nil {
		for i := range projects {
			if projects[i].Slug == idOrSlug {
				target = &projects[i]
				break
			}
		}
	}
	if target == nil {
		return models.ProjectDetail{}, ErrNotFound
	}
	detail := models.ProjectDetail{
		Project:      *target,
		Messages:     []models.ClientMessage{},
		ChangeOrders: []models.ChangeOrder{},
		Traces:       []models.AgentTrace{},
	}

	mRows, err := p.pool.Query(ctx, `
		SELECT id, project_id, sender, channel, content, classification, COALESCE(reasoning,''), external_msg_id, created_at
		FROM client_messages WHERE project_id = $1 ORDER BY created_at ASC, id ASC
	`, target.ID)
	if err == nil {
		defer mRows.Close()
		for mRows.Next() {
			var m models.ClientMessage
			if mRows.Scan(&m.ID, &m.ProjectID, &m.Sender, &m.Channel, &m.Content, &m.Classification, &m.Reasoning, &m.ExternalMsgID, &m.CreatedAt) == nil {
				detail.Messages = append(detail.Messages, m)
			}
		}
	}

	cRows, err := p.pool.Query(ctx, `
		SELECT id, project_id, source_message_id, COALESCE(document_number,''), summary, COALESCE(complexity_tier,'moderate'),
		       COALESCE(estimated_hours,0), COALESCE(additional_fee,0), COALESCE(to_char(proposed_deadline,'YYYY-MM-DD'),''),
		       COALESCE(tone,'warm'), COALESCE(drafted_message,''), gate_decision, COALESCE(approval_token,''),
		       client_status, COALESCE(client_note,''), client_responded_at, created_at
		FROM change_orders WHERE project_id = $1 ORDER BY created_at DESC, id DESC
	`, target.ID)
	if err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var co models.ChangeOrder
			if cRows.Scan(&co.ID, &co.ProjectID, &co.SourceMessageID, &co.DocumentNumber, &co.Summary, &co.ComplexityTier,
				&co.EstimatedHours, &co.AdditionalFee, &co.ProposedDeadline, &co.Tone, &co.DraftedMessage,
				&co.GateDecision, &co.ApprovalToken, &co.ClientStatus, &co.ClientNote, &co.ClientRespondedAt, &co.CreatedAt) == nil {
				co.ProjectTitle = target.Title
				co.ClientName = target.ClientName
				co.Reminders = p.listReminders(ctx, co.ID)
				detail.ChangeOrders = append(detail.ChangeOrders, co)
			}
		}
	}

	tRows, err := p.pool.Query(ctx, `
		SELECT id, project_id, message_id, step_order, tool_name, COALESCE(input_json,'{}'::jsonb), COALESCE(output_json,'{}'::jsonb),
		       status, COALESCE(duration_ms,0), created_at
		FROM agent_traces WHERE project_id = $1 ORDER BY created_at ASC, step_order ASC
	`, target.ID)
	if err == nil {
		defer tRows.Close()
		for tRows.Next() {
			var tr models.AgentTrace
			var inB, outB []byte
			if tRows.Scan(&tr.ID, &tr.ProjectID, &tr.MessageID, &tr.StepOrder, &tr.ToolName, &inB, &outB, &tr.Status, &tr.Duration, &tr.CreatedAt) == nil {
				_ = json.Unmarshal(inB, &tr.Input)
				_ = json.Unmarshal(outB, &tr.Output)
				detail.Traces = append(detail.Traces, tr)
			}
		}
	}
	return detail, nil
}

func (p *PostgresStore) listReminders(ctx context.Context, coID int64) []models.Reminder {
	rows, err := p.pool.Query(ctx, `
		SELECT id, change_order_id, scheduled_for, draft_message, status
		FROM reminders WHERE change_order_id = $1 ORDER BY scheduled_for ASC
	`, coID)
	if err != nil {
		return []models.Reminder{}
	}
	defer rows.Close()
	out := []models.Reminder{}
	idx := 0
	labels := []string{"H+1", "H+3", "H+7"}
	for rows.Next() {
		var r models.Reminder
		if rows.Scan(&r.ID, &r.ChangeOrderID, &r.ScheduledFor, &r.DraftMessage, &r.Status) == nil {
			if idx < len(labels) {
				r.Label = labels[idx]
			} else {
				r.Label = fmt.Sprintf("H+%d", idx+1)
			}
			idx++
			out = append(out, r)
		}
	}
	return out
}

func (p *PostgresStore) CreateProject(ctx context.Context, proj models.Project) (models.Project, error) {
	if proj.Slug == "" {
		proj.Slug = slugify(proj.Title) + "-" + strconv.FormatInt(time.Now().Unix()%10000, 10)
	}
	if proj.Deliverables == nil {
		proj.Deliverables = []string{}
	}
	if proj.Exclusions == nil {
		proj.Exclusions = []string{}
	}
	if proj.Status == "" {
		proj.Status = "active"
	}
	delivJ, _ := json.Marshal(proj.Deliverables)
	exclJ, _ := json.Marshal(proj.Exclusions)
	rulesJ, _ := json.Marshal(proj.RateRules)
	var dl any
	if proj.InitialDeadline != "" {
		dl = proj.InitialDeadline
	}
	err := p.pool.QueryRow(ctx, `
		INSERT INTO projects (slug, rate_card_id, title, client_name, client_whatsapp, category, raw_brief, deliverables_json, exclusions_json, revision_quota, revisions_used, pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)
		RETURNING id, created_at
	`, proj.Slug, proj.RateCardID, proj.Title, proj.ClientName, proj.ClientWhatsApp, proj.Category, proj.RawBrief, delivJ, exclJ, proj.RevisionQuota, proj.RevisionsUsed, proj.PricingMode, rulesJ, proj.HourlyRate, dl, proj.ContractValue, proj.Status).Scan(&proj.ID, &proj.CreatedAt)
	if err != nil {
		return models.Project{}, err
	}
	proj.DashboardStatus = "safe"
	return proj, nil
}

func (p *PostgresStore) UpdateProject(ctx context.Context, id int64, patch models.Project) (models.Project, error) {
	detail, err := p.GetProject(ctx, strconv.FormatInt(id, 10))
	if err != nil {
		return models.Project{}, err
	}
	cur := detail.Project
	if patch.Title != "" {
		cur.Title = patch.Title
	}
	if patch.ClientName != "" {
		cur.ClientName = patch.ClientName
	}
	if patch.ClientWhatsApp != "" {
		cur.ClientWhatsApp = patch.ClientWhatsApp
	}
	if patch.ContractValue > 0 {
		cur.ContractValue = patch.ContractValue
	}
	if patch.RevisionQuota > 0 {
		cur.RevisionQuota = patch.RevisionQuota
	}
	if patch.InitialDeadline != "" {
		cur.InitialDeadline = patch.InitialDeadline
	}
	if patch.PricingMode != "" {
		cur.PricingMode = patch.PricingMode
	}
	if patch.RateRules.MinorPct > 0 || patch.RateRules.MinorFlat > 0 || patch.RateRules.HourlyRate > 0 {
		cur.RateRules = patch.RateRules
	}
	if patch.Deliverables != nil {
		cur.Deliverables = patch.Deliverables
	}
	if patch.Exclusions != nil {
		cur.Exclusions = patch.Exclusions
	}
	delivJ, _ := json.Marshal(cur.Deliverables)
	exclJ, _ := json.Marshal(cur.Exclusions)
	rulesJ, _ := json.Marshal(cur.RateRules)
	var dl any
	if cur.InitialDeadline != "" {
		dl = cur.InitialDeadline
	}
	_, err = p.pool.Exec(ctx, `
		UPDATE projects SET title=$1, client_name=$2, client_whatsapp=$3, contract_value=$4, revision_quota=$5,
		initial_deadline=$6, pricing_mode=$7, rate_rules_json=$8, deliverables_json=$9, exclusions_json=$10
		WHERE id=$11
	`, cur.Title, cur.ClientName, cur.ClientWhatsApp, cur.ContractValue, cur.RevisionQuota, dl, cur.PricingMode, rulesJ, delivJ, exclJ, id)
	return cur, err
}

func (p *PostgresStore) IncrementRevisionUsed(ctx context.Context, projectID int64) (int, error) {
	var used int
	err := p.pool.QueryRow(ctx, `
		UPDATE projects SET revisions_used = LEAST(revision_quota, revisions_used + 1)
		WHERE id = $1 RETURNING revisions_used
	`, projectID).Scan(&used)
	return used, err
}

func (p *PostgresStore) CreateMessage(ctx context.Context, msg models.ClientMessage) (models.ClientMessage, error) {
	err := p.pool.QueryRow(ctx, `
		INSERT INTO client_messages (project_id, sender, channel, content, classification, reasoning, external_msg_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, created_at
	`, msg.ProjectID, msg.Sender, msg.Channel, msg.Content, msg.Classification, msg.Reasoning, msg.ExternalMsgID).Scan(&msg.ID, &msg.CreatedAt)
	return msg, err
}

func (p *PostgresStore) CreateTrace(ctx context.Context, t models.AgentTrace) (models.AgentTrace, error) {
	inJ, _ := json.Marshal(t.Input)
	outJ, _ := json.Marshal(t.Output)
	err := p.pool.QueryRow(ctx, `
		INSERT INTO agent_traces (project_id, message_id, step_order, tool_name, input_json, output_json, status, duration_ms)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`, t.ProjectID, t.MessageID, t.StepOrder, t.ToolName, inJ, outJ, t.Status, t.Duration).Scan(&t.ID, &t.CreatedAt)
	return t, err
}

func (p *PostgresStore) CreateChangeOrder(ctx context.Context, co models.ChangeOrder) (models.ChangeOrder, error) {
	if co.DocumentNumber == "" {
		co.DocumentNumber = fmt.Sprintf("CO-2026-%03d", time.Now().Unix()%900+100)
	}
	if co.GateDecision == "" {
		co.GateDecision = "pending"
	}
	if co.ClientStatus == "" {
		co.ClientStatus = "waiting"
	}
	var dl any
	if co.ProposedDeadline != "" {
		dl = co.ProposedDeadline
	}
	var tok any
	if co.ApprovalToken != "" {
		tok = co.ApprovalToken
	}
	err := p.pool.QueryRow(ctx, `
		INSERT INTO change_orders (project_id, source_message_id, document_number, summary, complexity_tier, estimated_hours, additional_fee, proposed_deadline, tone, drafted_message, gate_decision, approval_token, client_status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, created_at
	`, co.ProjectID, co.SourceMessageID, co.DocumentNumber, co.Summary, co.ComplexityTier, co.EstimatedHours, co.AdditionalFee, dl, co.Tone, co.DraftedMessage, co.GateDecision, tok, co.ClientStatus).Scan(&co.ID, &co.CreatedAt)
	return co, err
}

func (p *PostgresStore) GetChangeOrder(ctx context.Context, id int64) (models.ChangeOrder, error) {
	var co models.ChangeOrder
	err := p.pool.QueryRow(ctx, `
		SELECT co.id, co.project_id, pr.title, pr.client_name, co.source_message_id, COALESCE(co.document_number,''),
		       co.summary, COALESCE(co.complexity_tier,'moderate'), COALESCE(co.estimated_hours,0), COALESCE(co.additional_fee,0),
		       COALESCE(to_char(co.proposed_deadline,'YYYY-MM-DD'),''), COALESCE(co.tone,'warm'), COALESCE(co.drafted_message,''),
		       co.gate_decision, COALESCE(co.approval_token,''), co.client_status, COALESCE(co.client_note,''),
		       co.client_responded_at, co.created_at
		FROM change_orders co JOIN projects pr ON pr.id = co.project_id
		WHERE co.id = $1
	`, id).Scan(&co.ID, &co.ProjectID, &co.ProjectTitle, &co.ClientName, &co.SourceMessageID, &co.DocumentNumber,
		&co.Summary, &co.ComplexityTier, &co.EstimatedHours, &co.AdditionalFee,
		&co.ProposedDeadline, &co.Tone, &co.DraftedMessage,
		&co.GateDecision, &co.ApprovalToken, &co.ClientStatus, &co.ClientNote,
		&co.ClientRespondedAt, &co.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ChangeOrder{}, ErrNotFound
	}
	co.Reminders = p.listReminders(ctx, co.ID)
	return co, err
}

func (p *PostgresStore) GetChangeOrderByToken(ctx context.Context, token string) (models.ChangeOrder, models.Project, error) {
	var co models.ChangeOrder
	err := p.pool.QueryRow(ctx, `
		SELECT id, project_id, source_message_id, COALESCE(document_number,''), summary, COALESCE(complexity_tier,'moderate'),
		       COALESCE(estimated_hours,0), COALESCE(additional_fee,0), COALESCE(to_char(proposed_deadline,'YYYY-MM-DD'),''),
		       COALESCE(tone,'warm'), COALESCE(drafted_message,''), gate_decision, COALESCE(approval_token,''),
		       client_status, COALESCE(client_note,''), client_responded_at, created_at
		FROM change_orders WHERE approval_token = $1
	`, token).Scan(&co.ID, &co.ProjectID, &co.SourceMessageID, &co.DocumentNumber, &co.Summary, &co.ComplexityTier,
		&co.EstimatedHours, &co.AdditionalFee, &co.ProposedDeadline, &co.Tone, &co.DraftedMessage,
		&co.GateDecision, &co.ApprovalToken, &co.ClientStatus, &co.ClientNote, &co.ClientRespondedAt, &co.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.ChangeOrder{}, models.Project{}, ErrNotFound
	}
	if err != nil {
		return models.ChangeOrder{}, models.Project{}, err
	}
	detail, err := p.GetProject(ctx, strconv.FormatInt(co.ProjectID, 10))
	if err != nil {
		return co, models.Project{}, err
	}
	co.ProjectTitle = detail.Project.Title
	co.ClientName = detail.Project.ClientName
	co.Reminders = p.listReminders(ctx, co.ID)
	return co, detail.Project, nil
}

func (p *PostgresStore) UpdateChangeOrder(ctx context.Context, co models.ChangeOrder) (models.ChangeOrder, error) {
	var dl any
	if co.ProposedDeadline != "" {
		dl = co.ProposedDeadline
	}
	var tok any
	if co.ApprovalToken != "" {
		tok = co.ApprovalToken
	}
	_, err := p.pool.Exec(ctx, `
		UPDATE change_orders SET summary=$1, complexity_tier=$2, estimated_hours=$3, additional_fee=$4,
		proposed_deadline=$5, tone=$6, drafted_message=$7, gate_decision=$8, approval_token=$9,
		client_status=$10, client_note=$11, client_responded_at=$12
		WHERE id=$13
	`, co.Summary, co.ComplexityTier, co.EstimatedHours, co.AdditionalFee, dl, co.Tone, co.DraftedMessage,
		co.GateDecision, tok, co.ClientStatus, co.ClientNote, co.ClientRespondedAt, co.ID)
	co.Reminders = p.listReminders(ctx, co.ID)
	return co, err
}

func (p *PostgresStore) ReplaceReminders(ctx context.Context, coID int64, reminders []models.Reminder) ([]models.Reminder, error) {
	_, _ = p.pool.Exec(ctx, `DELETE FROM reminders WHERE change_order_id = $1`, coID)
	out := make([]models.Reminder, 0, len(reminders))
	for _, r := range reminders {
		r.ChangeOrderID = coID
		err := p.pool.QueryRow(ctx, `
			INSERT INTO reminders (change_order_id, scheduled_for, draft_message, status)
			VALUES ($1,$2,$3,$4) RETURNING id
		`, coID, r.ScheduledFor, r.DraftMessage, r.Status).Scan(&r.ID)
		if err == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

func (p *PostgresStore) UpdateReminderStatus(ctx context.Context, id int64, status string) (models.Reminder, error) {
	var r models.Reminder
	err := p.pool.QueryRow(ctx, `
		UPDATE reminders SET status = $1 WHERE id = $2
		RETURNING id, change_order_id, scheduled_for, draft_message, status
	`, status, id).Scan(&r.ID, &r.ChangeOrderID, &r.ScheduledFor, &r.DraftMessage, &r.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Reminder{}, ErrNotFound
	}
	return r, err
}

func (p *PostgresStore) ListRateCards(ctx context.Context) ([]models.RateCard, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT rc.id, rc.service_name, rc.pricing_mode, rc.rules_json, rc.is_default, rc.created_at,
		       (SELECT COUNT(*) FROM projects pr WHERE pr.rate_card_id = rc.id)
		FROM rate_cards rc ORDER BY rc.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.RateCard{}
	for rows.Next() {
		var rc models.RateCard
		var rB []byte
		if rows.Scan(&rc.ID, &rc.ServiceName, &rc.PricingMode, &rB, &rc.IsDefault, &rc.CreatedAt, &rc.ProjectCount) == nil {
			_ = json.Unmarshal(rB, &rc.Rules)
			out = append(out, rc)
		}
	}
	return out, nil
}

func (p *PostgresStore) GetRateCard(ctx context.Context, id int64) (models.RateCard, error) {
	var rc models.RateCard
	var rB []byte
	err := p.pool.QueryRow(ctx, `
		SELECT id, service_name, pricing_mode, rules_json, is_default, created_at FROM rate_cards WHERE id = $1
	`, id).Scan(&rc.ID, &rc.ServiceName, &rc.PricingMode, &rB, &rc.IsDefault, &rc.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.RateCard{}, ErrNotFound
	}
	_ = json.Unmarshal(rB, &rc.Rules)
	return rc, err
}

func (p *PostgresStore) CreateRateCard(ctx context.Context, rc models.RateCard) (models.RateCard, error) {
	rj, _ := json.Marshal(rc.Rules)
	if rc.IsDefault {
		_, _ = p.pool.Exec(ctx, `UPDATE rate_cards SET is_default = false`)
	}
	err := p.pool.QueryRow(ctx, `
		INSERT INTO rate_cards (service_name, pricing_mode, rules_json, is_default)
		VALUES ($1,$2,$3,$4) RETURNING id, created_at
	`, rc.ServiceName, rc.PricingMode, rj, rc.IsDefault).Scan(&rc.ID, &rc.CreatedAt)
	return rc, err
}

func (p *PostgresStore) UpdateRateCard(ctx context.Context, id int64, rc models.RateCard) (models.RateCard, error) {
	rj, _ := json.Marshal(rc.Rules)
	_, err := p.pool.Exec(ctx, `
		UPDATE rate_cards SET service_name=$1, pricing_mode=$2, rules_json=$3, is_default=$4 WHERE id=$5
	`, rc.ServiceName, rc.PricingMode, rj, rc.IsDefault, id)
	rc.ID = id
	return rc, err
}

func (p *PostgresStore) DeleteRateCard(ctx context.Context, id int64) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM rate_cards WHERE id = $1`, id)
	return err
}

func (p *PostgresStore) ResetDefaultRateCards(ctx context.Context) ([]models.RateCard, error) {
	_, _ = p.pool.Exec(ctx, `DELETE FROM rate_cards`)
	for _, rc := range DefaultRateCards() {
		_, _ = p.CreateRateCard(ctx, rc)
	}
	return p.ListRateCards(ctx)
}

func (p *PostgresStore) ListCalendarSlots(ctx context.Context) ([]models.CalendarSlot, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, title, to_char(start_date,'YYYY-MM-DD'), to_char(end_date,'YYYY-MM-DD'), source
		FROM calendar_slots ORDER BY start_date ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.CalendarSlot{}
	for rows.Next() {
		var s models.CalendarSlot
		if rows.Scan(&s.ID, &s.Title, &s.StartDate, &s.EndDate, &s.Source) == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func (p *PostgresStore) CreateCalendarSlot(ctx context.Context, s models.CalendarSlot) (models.CalendarSlot, error) {
	if s.Source == "" {
		s.Source = "demo_schedule"
	}
	err := p.pool.QueryRow(ctx, `
		INSERT INTO calendar_slots (title, start_date, end_date, source)
		VALUES ($1,$2,$3,$4) RETURNING id
	`, s.Title, s.StartDate, s.EndDate, s.Source).Scan(&s.ID)
	return s, err
}

func (p *PostgresStore) DeleteCalendarSlot(ctx context.Context, id int64) error {
	_, err := p.pool.Exec(ctx, `DELETE FROM calendar_slots WHERE id = $1`, id)
	return err
}

func (p *PostgresStore) ListNotifications(ctx context.Context) ([]models.Notification, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, project_id, title, body, kind, COALESCE(action_label,''), COALESCE(action_href,''), is_read, created_at
		FROM notifications ORDER BY created_at DESC LIMIT 50
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if rows.Scan(&n.ID, &n.ProjectID, &n.Title, &n.Body, &n.Kind, &n.ActionLabel, &n.ActionHref, &n.IsRead, &n.CreatedAt) == nil {
			out = append(out, n)
		}
	}
	return out, nil
}

func (p *PostgresStore) CreateNotification(ctx context.Context, n models.Notification) (models.Notification, error) {
	err := p.pool.QueryRow(ctx, `
		INSERT INTO notifications (project_id, title, body, kind, action_label, action_href, is_read)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING id, created_at
	`, n.ProjectID, n.Title, n.Body, n.Kind, n.ActionLabel, n.ActionHref, n.IsRead).Scan(&n.ID, &n.CreatedAt)
	return n, err
}

func (p *PostgresStore) MarkNotificationRead(ctx context.Context, id int64) error {
	_, err := p.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE id = $1`, id)
	return err
}

func (p *PostgresStore) MarkAllNotificationsRead(ctx context.Context) error {
	_, err := p.pool.Exec(ctx, `UPDATE notifications SET is_read = true`)
	return err
}

func (p *PostgresStore) GetSettings(ctx context.Context) (models.WorkspaceSettings, error) {
	var s models.WorkspaceSettings
	err := p.pool.QueryRow(ctx, `
		SELECT full_name, studio_name, email, whatsapp_business, timezone, default_payment_terms,
		       COALESCE(avatar_url,''), COALESCE(avatar_key,''), COALESCE(studio_logo_url,''), COALESCE(studio_logo_key,''), google_calendar_connected
		FROM workspace_settings WHERE id = 1
	`).Scan(&s.FullName, &s.StudioName, &s.Email, &s.WhatsAppBusiness, &s.Timezone, &s.DefaultPaymentTerms,
		&s.AvatarURL, &s.AvatarKey, &s.StudioLogoURL, &s.StudioLogoKey, &s.GoogleCalendarConnected)
	if errors.Is(err, pgx.ErrNoRows) {
		return DefaultSettings(), nil
	}
	return s, err
}

func (p *PostgresStore) UpdateSettings(ctx context.Context, s models.WorkspaceSettings) (models.WorkspaceSettings, error) {
	_, err := p.pool.Exec(ctx, `
		INSERT INTO workspace_settings (id, full_name, studio_name, email, whatsapp_business, timezone, default_payment_terms, avatar_url, avatar_key, studio_logo_url, studio_logo_key, google_calendar_connected, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now())
		ON CONFLICT (id) DO UPDATE SET
			full_name = EXCLUDED.full_name,
			studio_name = EXCLUDED.studio_name,
			email = EXCLUDED.email,
			whatsapp_business = EXCLUDED.whatsapp_business,
			timezone = EXCLUDED.timezone,
			default_payment_terms = EXCLUDED.default_payment_terms,
			avatar_url = EXCLUDED.avatar_url,
			avatar_key = COALESCE(NULLIF(EXCLUDED.avatar_key, ''), workspace_settings.avatar_key),
			studio_logo_url = EXCLUDED.studio_logo_url,
			studio_logo_key = COALESCE(NULLIF(EXCLUDED.studio_logo_key, ''), workspace_settings.studio_logo_key),
			google_calendar_connected = EXCLUDED.google_calendar_connected,
			updated_at = now()
	`, s.FullName, s.StudioName, s.Email, s.WhatsAppBusiness, s.Timezone, s.DefaultPaymentTerms, s.AvatarURL, s.AvatarKey, s.StudioLogoURL, s.StudioLogoKey, s.GoogleCalendarConnected)
	return s, err
}

func (p *PostgresStore) RegisterUser(ctx context.Context, u models.User, passwordHash string) (models.User, error) {
	email := strings.ToLower(strings.TrimSpace(u.Email))
	err := p.pool.QueryRow(ctx, `
		INSERT INTO users (full_name, studio_name, email, password_hash, is_demo)
		VALUES ($1,$2,$3,$4,false) RETURNING id, created_at
	`, u.FullName, u.StudioName, email, passwordHash).Scan(&u.ID, &u.CreatedAt)
	u.Email = email
	return u, err
}

func (p *PostgresStore) FindUserByEmail(ctx context.Context, email string) (models.User, string, error) {
	var u models.User
	var hash string
	err := p.pool.QueryRow(ctx, `
		SELECT id, full_name, studio_name, email, is_demo, password_hash, created_at
		FROM users WHERE LOWER(email) = LOWER($1)
	`, email).Scan(&u.ID, &u.FullName, &u.StudioName, &u.Email, &u.IsDemo, &hash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, "", ErrNotFound
	}
	return u, hash, err
}

func (p *PostgresStore) GetDemoUser(ctx context.Context) (models.User, error) {
	var u models.User
	err := p.pool.QueryRow(ctx, `
		SELECT id, full_name, studio_name, email, is_demo, created_at
		FROM users WHERE is_demo = true ORDER BY id ASC LIMIT 1
	`).Scan(&u.ID, &u.FullName, &u.StudioName, &u.Email, &u.IsDemo, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return BuildDemoSeed().DemoUser, nil
	}
	return u, err
}

func (p *PostgresStore) CreateMediaAsset(ctx context.Context, a models.MediaAsset) (models.MediaAsset, error) {
	err := p.pool.QueryRow(ctx, `
		INSERT INTO media_assets (bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at
	`, a.Bucket, a.ObjectKey, a.PublicURL, a.Folder, a.OriginalName, a.ContentType, a.SizeBytes, a.ProjectID).Scan(&a.ID, &a.CreatedAt)
	return a, err
}

func (p *PostgresStore) ListMediaAssets(ctx context.Context, projectID *int64, folder string) ([]models.MediaAsset, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT id, bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id, created_at
		FROM media_assets
		WHERE ($1::bigint IS NULL OR project_id = $1)
		  AND ($2 = '' OR folder = $2)
		ORDER BY created_at DESC, id DESC
	`, projectID, folder)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []models.MediaAsset{}
	for rows.Next() {
		var a models.MediaAsset
		if rows.Scan(&a.ID, &a.Bucket, &a.ObjectKey, &a.PublicURL, &a.Folder, &a.OriginalName, &a.ContentType, &a.SizeBytes, &a.ProjectID, &a.CreatedAt) == nil {
			out = append(out, a)
		}
	}
	return out, nil
}

func (p *PostgresStore) DeleteMediaAsset(ctx context.Context, id int64) (models.MediaAsset, error) {
	var a models.MediaAsset
	err := p.pool.QueryRow(ctx, `
		DELETE FROM media_assets WHERE id = $1
		RETURNING id, bucket, object_key, public_url, folder, original_name, content_type, size_bytes, project_id, created_at
	`, id).Scan(&a.ID, &a.Bucket, &a.ObjectKey, &a.PublicURL, &a.Folder, &a.OriginalName, &a.ContentType, &a.SizeBytes, &a.ProjectID, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.MediaAsset{}, ErrNotFound
	}
	return a, err
}
