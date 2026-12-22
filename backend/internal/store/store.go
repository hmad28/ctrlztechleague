package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrDemoProtected = errors.New("proyek demo bawaan tidak dapat dihapus; gunakan reset-demo")
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// --- Studio Profile & Calendar ---

func (s *Store) GetDefaultProfile(ctx context.Context) (models.StudioProfile, error) {
	var p models.StudioProfile
	var slotsRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, slug, studio_name, owner_name, email, whatsapp, timezone,
		       payment_terms, COALESCE(avatar_url, ''), COALESCE(avatar_key, ''),
		       COALESCE(logo_url, ''), COALESCE(logo_key, ''),
		       calendar_connected, busy_slots_json, created_at
		FROM studio_profiles
		WHERE slug = 'default-demo'
		LIMIT 1
	`).Scan(
		&p.ID, &p.Slug, &p.StudioName, &p.OwnerName, &p.Email, &p.WhatsApp, &p.Timezone,
		&p.PaymentTerms, &p.AvatarURL, &p.AvatarKey, &p.LogoURL, &p.LogoKey,
		&p.CalendarConnected, &slotsRaw, &p.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StudioProfile{
				Slug:         "default-demo",
				StudioName:   "Studio Takar Demo",
				OwnerName:    "Freelancer Demo",
				Email:        "demo@takarin.app",
				Timezone:     "WIB",
				PaymentTerms: "Pelunasan maksimal H+3 setelah Change Order disetujui.",
				BusySlots:    []models.BusySlot{},
			}, nil
		}
		return p, err
	}
	if len(slotsRaw) > 0 {
		_ = json.Unmarshal(slotsRaw, &p.BusySlots)
	}
	if p.BusySlots == nil {
		p.BusySlots = []models.BusySlot{}
	}
	return p, nil
}

func (s *Store) UpdateDefaultProfile(ctx context.Context, in models.StudioProfile) (models.StudioProfile, error) {
	if in.BusySlots == nil {
		in.BusySlots = []models.BusySlot{}
	}
	slotsRaw, err := json.Marshal(in.BusySlots)
	if err != nil {
		return models.StudioProfile{}, err
	}
	if in.Timezone == "" {
		in.Timezone = "WIB"
	}
	_, err = s.pool.Exec(ctx, `
		UPDATE studio_profiles
		SET studio_name = $1, owner_name = $2, email = $3, whatsapp = $4,
		    timezone = $5, payment_terms = $6, calendar_connected = $7, busy_slots_json = $8
		WHERE slug = 'default-demo'
	`, in.StudioName, in.OwnerName, in.Email, in.WhatsApp, in.Timezone, in.PaymentTerms, in.CalendarConnected, slotsRaw)
	if err != nil {
		return models.StudioProfile{}, err
	}
	return s.GetDefaultProfile(ctx)
}

// --- Rate Cards ---

func (s *Store) ListRateCards(ctx context.Context) ([]models.RateCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, service_name, pricing_mode, rules_json, is_default, created_at
		FROM rate_cards
		ORDER BY is_default DESC, id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]models.RateCard, 0)
	for rows.Next() {
		rc, err := scanRateCard(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rc)
	}
	return out, rows.Err()
}

func (s *Store) GetRateCard(ctx context.Context, id int64) (models.RateCard, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, service_name, pricing_mode, rules_json, is_default, created_at
		FROM rate_cards
		WHERE id = $1
	`, id)
	rc, err := scanRateCard(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return rc, ErrNotFound
	}
	return rc, err
}

func (s *Store) CreateRateCard(ctx context.Context, serviceName, pricingMode string, rules models.RateRules, isDefault bool) (models.RateCard, error) {
	rulesRaw, err := json.Marshal(rules)
	if err != nil {
		return models.RateCard{}, err
	}
	if isDefault {
		_, _ = s.pool.Exec(ctx, `UPDATE rate_cards SET is_default = false WHERE is_default = true`)
	}
	row := s.pool.QueryRow(ctx, `
		INSERT INTO rate_cards (service_name, pricing_mode, rules_json, is_default)
		VALUES ($1, $2, $3, $4)
		RETURNING id, service_name, pricing_mode, rules_json, is_default, created_at
	`, serviceName, pricingMode, rulesRaw, isDefault)
	return scanRateCard(row)
}

func (s *Store) UpdateRateCard(ctx context.Context, id int64, serviceName, pricingMode string, rules models.RateRules, isDefault bool) (models.RateCard, error) {
	rulesRaw, err := json.Marshal(rules)
	if err != nil {
		return models.RateCard{}, err
	}
	if isDefault {
		_, _ = s.pool.Exec(ctx, `UPDATE rate_cards SET is_default = false WHERE is_default = true AND id <> $1`, id)
	}
	row := s.pool.QueryRow(ctx, `
		UPDATE rate_cards
		SET service_name = $2, pricing_mode = $3, rules_json = $4, is_default = $5
		WHERE id = $1
		RETURNING id, service_name, pricing_mode, rules_json, is_default, created_at
	`, id, serviceName, pricingMode, rulesRaw, isDefault)
	rc, err := scanRateCard(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return rc, ErrNotFound
	}
	return rc, err
}

func (s *Store) DeleteRateCard(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM rate_cards WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) ResetDefaultRateCards(ctx context.Context) ([]models.RateCard, error) {
	presets := []struct {
		name      string
		mode      string
		rules     models.RateRules
		isDefault bool
	}{
		{"Video Editing", models.PricingComplexityPercent, models.RateRules{MinorPct: 10, ModeratePct: 20, MajorPct: 40, HourlyRate: 150000}, true},
		{"Web Development", models.PricingComplexityPercent, models.RateRules{MinorPct: 10, ModeratePct: 25, MajorPct: 45, HourlyRate: 200000}, false},
		{"Desain Grafis", models.PricingComplexityPercent, models.RateRules{MinorPct: 10, ModeratePct: 20, MajorPct: 35, HourlyRate: 125000}, false},
	}
	for _, p := range presets {
		rulesRaw, _ := json.Marshal(p.rules)
		_, err := s.pool.Exec(ctx, `
			INSERT INTO rate_cards (service_name, pricing_mode, rules_json, is_default)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (service_name) DO UPDATE
			SET pricing_mode = EXCLUDED.pricing_mode,
			    rules_json = EXCLUDED.rules_json,
			    is_default = EXCLUDED.is_default
		`, p.name, p.mode, rulesRaw, p.isDefault)
		if err != nil {
			return nil, fmt.Errorf("reset rate card %s: %w", p.name, err)
		}
	}
	return s.ListRateCards(ctx)
}

func scanRateCard(row pgx.Row) (models.RateCard, error) {
	var rc models.RateCard
	var rulesRaw []byte
	err := row.Scan(&rc.ID, &rc.ServiceName, &rc.PricingMode, &rulesRaw, &rc.IsDefault, &rc.CreatedAt)
	if err != nil {
		return rc, err
	}
	if len(rulesRaw) > 0 {
		_ = json.Unmarshal(rulesRaw, &rc.Rules)
	}
	return rc, nil
}

// --- Notifications ---

func (s *Store) ListNotifications(ctx context.Context, unreadOnly bool) ([]models.Notification, int, error) {
	query := `
		SELECT id, project_id, change_order_id, kind, title, body, is_read, created_at
		FROM notifications
	`
	if unreadOnly {
		query += ` WHERE is_read = false`
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT 50`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]models.Notification, 0)
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(&n.ID, &n.ProjectID, &n.ChangeOrderID, &n.Kind, &n.Title, &n.Body, &n.IsRead, &n.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, n)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var unreadCount int
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE is_read = false`).Scan(&unreadCount); err != nil {
		return nil, 0, err
	}
	return items, unreadCount, nil
}

func (s *Store) CreateNotification(ctx context.Context, projectID, changeOrderID *int64, kind, title, body string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO notifications (project_id, change_order_id, kind, title, body)
		VALUES ($1, $2, $3, $4, $5)
	`, projectID, changeOrderID, kind, title, body)
	return err
}

func (s *Store) MarkNotificationsRead(ctx context.Context, id *int64) error {
	if id != nil {
		_, err := s.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE id = $1`, *id)
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE notifications SET is_read = true WHERE is_read = false`)
	return err
}

func formatDatePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format("2006-01-02")
	return &s
}
