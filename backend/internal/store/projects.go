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
)

func (s *Store) ListProjects(ctx context.Context) ([]models.ProjectListItem, models.DashboardMetrics, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.id, p.slug, p.is_demo, p.rate_card_id, p.title, p.client_name, COALESCE(p.client_whatsapp, ''),
		       COALESCE(p.category, ''), p.raw_brief, COALESCE(p.brief_file_url, ''), COALESCE(p.brief_file_key, ''),
		       p.deliverables_json, p.excluded_items_json,
		       p.revision_quota, p.revisions_used, p.pricing_mode, p.rate_rules_json, p.hourly_rate,
		       p.initial_deadline, p.contract_value, p.status, p.created_at,
		       COALESCE(SUM(CASE WHEN co.gate_decision = 'pending' THEN 1 ELSE 0 END), 0) AS pending_approvals,
		       COALESCE(SUM(CASE WHEN co.gate_decision = 'approved_to_bill' AND co.client_status = 'accepted' THEN 1 ELSE 0 END), 0) AS accepted_orders,
		       COALESCE(SUM(CASE WHEN co.gate_decision = 'approved_to_bill' THEN COALESCE(co.additional_fee, 0) ELSE 0 END), 0) AS revenue_protected
		FROM projects p
		LEFT JOIN change_orders co ON co.project_id = p.id
		GROUP BY p.id
		ORDER BY p.is_demo DESC, p.created_at DESC, p.id DESC
	`)
	if err != nil {
		return nil, models.DashboardMetrics{}, err
	}
	defer rows.Close()

	items := make([]models.ProjectListItem, 0)
	var metrics models.DashboardMetrics

	for rows.Next() {
		var item models.ProjectListItem
		var delivRaw, exclRaw, rulesRaw []byte
		var initDeadline *time.Time
		err := rows.Scan(
			&item.ID, &item.Slug, &item.IsDemo, &item.RateCardID, &item.Title, &item.ClientName,
			&item.ClientWhatsApp, &item.Category, &item.RawBrief, &item.BriefFileURL, &item.BriefFileKey,
			&delivRaw, &exclRaw,
			&item.RevisionQuota, &item.RevisionsUsed, &item.PricingMode, &rulesRaw, &item.HourlyRate,
			&initDeadline, &item.ContractValue, &item.Status, &item.CreatedAt,
			&item.PendingApprovals, &item.AcceptedOrders, &item.RevenueProtected,
		)
		if err != nil {
			return nil, models.DashboardMetrics{}, err
		}
		decodeProjectJSON(&item.Project, delivRaw, exclRaw, rulesRaw, initDeadline)
		if item.Status == "active" {
			metrics.ActiveProjects++
		}
		metrics.PendingApprovals += int(item.PendingApprovals)
		metrics.RevenueProtected += item.RevenueProtected
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, models.DashboardMetrics{}, err
	}

	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM client_messages WHERE classification IN ('OUT_OF_SCOPE', 'GRAY_AREA')
	`).Scan(&metrics.ScopeCreepCount); err != nil {
		return nil, models.DashboardMetrics{}, err
	}

	return items, metrics, nil
}

func (s *Store) GetProjectByIDOrSlug(ctx context.Context, idOrSlug string) (models.Project, error) {
	idOrSlug = strings.TrimSpace(idOrSlug)
	var row pgx.Row
	if id, err := strconv.ParseInt(idOrSlug, 10, 64); err == nil {
		row = s.pool.QueryRow(ctx, projectSelectSQL+` WHERE id = $1`, id)
	} else {
		row = s.pool.QueryRow(ctx, projectSelectSQL+` WHERE slug = $1`, idOrSlug)
	}
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Store) FindProjectByClientWhatsApp(ctx context.Context, wa string) (models.Project, error) {
	normalized := normalizePhone(wa)
	if normalized == "" {
		return models.Project{}, ErrNotFound
	}
	row := s.pool.QueryRow(ctx, projectSelectSQL+` WHERE regexp_replace(COALESCE(client_whatsapp, ''), '[^0-9]', '', 'g') = $1 ORDER BY id DESC LIMIT 1`, normalized)
	p, err := scanProject(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, err
}

func (s *Store) CreateProject(ctx context.Context, p models.Project) (models.Project, error) {
	if p.Deliverables == nil {
		p.Deliverables = []string{}
	}
	if p.ExcludedItems == nil {
		p.ExcludedItems = []string{}
	}
	if p.PricingMode == "" {
		p.PricingMode = models.PricingComplexityPercent
	}
	if p.Status == "" {
		p.Status = "active"
	}

	delivRaw, _ := json.Marshal(p.Deliverables)
	exclRaw, _ := json.Marshal(p.ExcludedItems)
	rulesRaw, _ := json.Marshal(p.RateRules)

	var deadlineArg *string
	if p.InitialDeadline != nil && strings.TrimSpace(*p.InitialDeadline) != "" {
		d := strings.TrimSpace(*p.InitialDeadline)
		deadlineArg = &d
	}

	row := s.pool.QueryRow(ctx, `
		INSERT INTO projects (
			slug, is_demo, rate_card_id, title, client_name, client_whatsapp, category, raw_brief,
			deliverables_json, excluded_items_json, revision_quota, revisions_used,
			pricing_mode, rate_rules_json, hourly_rate, initial_deadline, contract_value, status
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, NULLIF($16, '')::date, $17, $18)
		RETURNING id, slug, is_demo, rate_card_id, title, client_name, COALESCE(client_whatsapp, ''),
		          COALESCE(category, ''), raw_brief, COALESCE(brief_file_url, ''), COALESCE(brief_file_key, ''),
		          deliverables_json, excluded_items_json,
		          revision_quota, revisions_used, pricing_mode, rate_rules_json, hourly_rate,
		          initial_deadline, contract_value, status, created_at
	`,
		p.Slug, p.IsDemo, p.RateCardID, p.Title, p.ClientName, p.ClientWhatsApp, p.Category, p.RawBrief,
		delivRaw, exclRaw, p.RevisionQuota, p.RevisionsUsed,
		p.PricingMode, rulesRaw, p.HourlyRate, deadlineArg, p.ContractValue, p.Status,
	)
	return scanProject(row)
}

func (s *Store) UpdateProjectSettings(ctx context.Context, id int64, clientWA *string, revisionQuota *int, pricingMode *string, rateRules *models.RateRules, hourlyRate *int64, deliverables []string, excludedItems []string) (models.Project, error) {
	curr, err := s.GetProjectByIDOrSlug(ctx, strconv.FormatInt(id, 10))
	if err != nil {
		return models.Project{}, err
	}
	if clientWA != nil {
		curr.ClientWhatsApp = strings.TrimSpace(*clientWA)
	}
	if revisionQuota != nil && *revisionQuota >= 0 {
		curr.RevisionQuota = *revisionQuota
	}
	if pricingMode != nil && *pricingMode != "" {
		curr.PricingMode = *pricingMode
	}
	if rateRules != nil {
		curr.RateRules = *rateRules
	}
	if hourlyRate != nil && *hourlyRate >= 0 {
		curr.HourlyRate = *hourlyRate
	}
	if deliverables != nil {
		curr.Deliverables = deliverables
	}
	if excludedItems != nil {
		curr.ExcludedItems = excludedItems
	}

	delivRaw, _ := json.Marshal(curr.Deliverables)
	exclRaw, _ := json.Marshal(curr.ExcludedItems)
	rulesRaw, _ := json.Marshal(curr.RateRules)

	row := s.pool.QueryRow(ctx, `
		UPDATE projects
		SET client_whatsapp = $2, revision_quota = $3, pricing_mode = $4,
		    rate_rules_json = $5, hourly_rate = $6, deliverables_json = $7, excluded_items_json = $8
		WHERE id = $1
		RETURNING id, slug, is_demo, rate_card_id, title, client_name, COALESCE(client_whatsapp, ''),
		          COALESCE(category, ''), raw_brief, COALESCE(brief_file_url, ''), COALESCE(brief_file_key, ''),
		          deliverables_json, excluded_items_json,
		          revision_quota, revisions_used, pricing_mode, rate_rules_json, hourly_rate,
		          initial_deadline, contract_value, status, created_at
	`, id, curr.ClientWhatsApp, curr.RevisionQuota, curr.PricingMode, rulesRaw, curr.HourlyRate, delivRaw, exclRaw)
	return scanProject(row)
}

func (s *Store) IncrementRevisionsUsed(ctx context.Context, projectID int64) (int, error) {
	var used int
	err := s.pool.QueryRow(ctx, `
		UPDATE projects SET revisions_used = revisions_used + 1 WHERE id = $1 RETURNING revisions_used
	`, projectID).Scan(&used)
	return used, err
}

// ResetDemoProject mengembalikan proyek demo ke kondisi awal agar juri bisa mengulang demo dari nol.
func (s *Store) ResetDemoProject(ctx context.Context, projectID int64) (models.Project, error) {
	p, err := s.GetProjectByIDOrSlug(ctx, strconv.FormatInt(projectID, 10))
	if err != nil {
		return models.Project{}, err
	}
	if !p.IsDemo {
		return models.Project{}, fmt.Errorf("hanya proyek demo yang bisa di-reset")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return models.Project{}, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM notifications WHERE project_id = $1`, p.ID); err != nil {
		return models.Project{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM agent_traces WHERE project_id = $1`, p.ID); err != nil {
		return models.Project{}, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM change_orders WHERE project_id = $1`, p.ID); err != nil {
		return models.Project{}, err
	}

	// Pertahankan hanya pesan seed awal (ID terkecil sebanyak kuota awal / 1-2 pesan)
	keepCount := 2
	if p.Slug != nil && *p.Slug == "demo-web-dev" {
		keepCount = 1
	}
	if _, err := tx.Exec(ctx, `
		DELETE FROM client_messages
		WHERE project_id = $1
		  AND id NOT IN (
		      SELECT id FROM client_messages WHERE project_id = $1 ORDER BY id ASC LIMIT $2
		  )
	`, p.ID, keepCount); err != nil {
		return models.Project{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE projects SET revisions_used = $2 WHERE id = $1`, p.ID, keepCount); err != nil {
		return models.Project{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.Project{}, err
	}
	return s.GetProjectByIDOrSlug(ctx, strconv.FormatInt(p.ID, 10))
}

// DeleteProject menghapus proyek non-demo; proyek demo bawaan dilindungi agar landing page tetap aman.
func (s *Store) DeleteProject(ctx context.Context, idOrSlug string) (int64, error) {
	p, err := s.GetProjectByIDOrSlug(ctx, idOrSlug)
	if err != nil {
		return 0, err
	}
	if p.IsDemo {
		return 0, ErrDemoProtected
	}
	tag, err := s.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, p.ID)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, ErrNotFound
	}
	return p.ID, nil
}

const projectSelectSQL = `
	SELECT id, slug, is_demo, rate_card_id, title, client_name, COALESCE(client_whatsapp, ''),
	       COALESCE(category, ''), raw_brief, COALESCE(brief_file_url, ''), COALESCE(brief_file_key, ''),
	       deliverables_json, excluded_items_json,
	       revision_quota, revisions_used, pricing_mode, rate_rules_json, hourly_rate,
	       initial_deadline, contract_value, status, created_at
	FROM projects
`

func scanProject(row pgx.Row) (models.Project, error) {
	var p models.Project
	var delivRaw, exclRaw, rulesRaw []byte
	var initDeadline *time.Time
	err := row.Scan(
		&p.ID, &p.Slug, &p.IsDemo, &p.RateCardID, &p.Title, &p.ClientName, &p.ClientWhatsApp,
		&p.Category, &p.RawBrief, &p.BriefFileURL, &p.BriefFileKey, &delivRaw, &exclRaw,
		&p.RevisionQuota, &p.RevisionsUsed, &p.PricingMode, &rulesRaw, &p.HourlyRate,
		&initDeadline, &p.ContractValue, &p.Status, &p.CreatedAt,
	)
	if err != nil {
		return p, err
	}
	decodeProjectJSON(&p, delivRaw, exclRaw, rulesRaw, initDeadline)
	return p, nil
}

func decodeProjectJSON(p *models.Project, delivRaw, exclRaw, rulesRaw []byte, initDeadline *time.Time) {
	if len(delivRaw) > 0 {
		_ = json.Unmarshal(delivRaw, &p.Deliverables)
	}
	if p.Deliverables == nil {
		p.Deliverables = []string{}
	}
	if len(exclRaw) > 0 {
		_ = json.Unmarshal(exclRaw, &p.ExcludedItems)
	}
	if p.ExcludedItems == nil {
		p.ExcludedItems = []string{}
	}
	if len(rulesRaw) > 0 {
		_ = json.Unmarshal(rulesRaw, &p.RateRules)
	}
	p.InitialDeadline = formatDatePtr(initDeadline)
}

func normalizePhone(s string) string {
	var b strings.Builder
	for _, r := range s {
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
