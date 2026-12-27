package store

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

type MemoryStore struct {
	mu            sync.RWMutex
	rateCards     []models.RateCard
	projects      []models.Project
	messages      []models.ClientMessage
	changeOrders  []models.ChangeOrder
	traces        []models.AgentTrace
	reminders     []models.Reminder
	calendarSlots []models.CalendarSlot
	notifications []models.Notification
	mediaAssets   []models.MediaAsset
	settings      models.WorkspaceSettings
	users         []userRecord
	nextID        map[string]int64
}

type userRecord struct {
	user models.User
	hash string
}

func NewMemoryStore() *MemoryStore {
	seed := BuildDemoSeed()
	return &MemoryStore{
		rateCards:     seed.RateCards,
		projects:      seed.Projects,
		messages:      seed.Messages,
		changeOrders:  seed.ChangeOrders,
		traces:        seed.Traces,
		reminders:     seed.Reminders,
		calendarSlots: seed.CalendarSlots,
		notifications: seed.Notifications,
		settings:      seed.Settings,
		users:         []userRecord{{user: seed.DemoUser, hash: "demo"}},
		nextID: map[string]int64{
			"rate_card":    10,
			"project":      10,
			"message":      100,
			"change_order": 20,
			"trace":        200,
			"reminder":     100,
			"slot":         10,
			"notification": 50,
			"media_asset":  1,
			"user":         10,
		},
	}
}

func (m *MemoryStore) Mode() string { return "memory" }

func (m *MemoryStore) alloc(kind string) int64 {
	id := m.nextID[kind]
	m.nextID[kind] = id + 1
	return id
}

func (m *MemoryStore) findProjectIndexLocked(idOrSlug string) int {
	if id, err := strconv.ParseInt(idOrSlug, 10, 64); err == nil {
		for i := range m.projects {
			if m.projects[i].ID == id {
				return i
			}
		}
	}
	for i := range m.projects {
		if m.projects[i].Slug == idOrSlug {
			return i
		}
	}
	return -1
}

func (m *MemoryStore) computeProjectSummaryLocked(p models.Project) models.Project {
	var oosCount int
	var pendingFee int64
	var protected int64
	hasPending := false
	for _, msg := range m.messages {
		if msg.ProjectID == p.ID && msg.Classification != nil && *msg.Classification != "IN_SCOPE" {
			oosCount++
		}
	}
	for _, co := range m.changeOrders {
		if co.ProjectID != p.ID {
			continue
		}
		if co.GateDecision == "pending" {
			pendingFee += co.AdditionalFee
			hasPending = true
		} else if co.GateDecision == "approved_to_bill" && co.ClientStatus == "accepted" {
			protected += co.AdditionalFee
		}
	}
	if p.RateCardID != nil {
		for _, rc := range m.rateCards {
			if rc.ID == *p.RateCardID {
				p.RateCardName = rc.ServiceName
				break
			}
		}
	}
	p.OutOfScopeCount = oosCount
	p.PendingFee = pendingFee
	p.ProtectedRevenue = protected
	if hasPending {
		p.DashboardStatus = "needs_approval"
	} else {
		p.DashboardStatus = "safe"
	}
	return p
}

func (m *MemoryStore) GetDashboardSummary(_ context.Context) (models.DashboardSummary, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var sum models.DashboardSummary
	var totalQuota, totalUsed int
	sum.Projects = make([]models.Project, 0, len(m.projects))
	for _, p := range m.projects {
		cp := m.computeProjectSummaryLocked(p)
		sum.Projects = append(sum.Projects, cp)
		sum.ActiveProjects++
		sum.OutOfScopeItems += cp.OutOfScopeCount
		sum.RevenueProtected += cp.ProtectedRevenue
		if cp.DashboardStatus == "needs_approval" {
			sum.PendingProjects++
		} else {
			sum.SafeProjects++
		}
		totalQuota += p.RevisionQuota
		totalUsed += p.RevisionsUsed
	}
	if totalQuota > 0 {
		sum.ScopeUtilization = float64(totalUsed) / float64(totalQuota) * 100
		if sum.ScopeUtilization > 100 {
			sum.ScopeUtilization = 100
		}
	}
	cos := make([]models.ChangeOrder, 0, len(m.changeOrders))
	for _, co := range m.changeOrders {
		if co.GateDecision == "approved_to_bill" && co.ClientStatus == "accepted" {
			sum.ApprovedCOs++
		} else if co.ClientStatus == "waiting" {
			sum.WaitingClientCOs++
		}
		cCopy := co
		for _, p := range m.projects {
			if p.ID == co.ProjectID {
				cCopy.ProjectTitle = p.Title
				cCopy.ClientName = p.ClientName
				break
			}
		}
		cos = append(cos, cCopy)
	}
	sort.Slice(cos, func(i, j int) bool { return cos[i].CreatedAt.After(cos[j].CreatedAt) })
	sum.RecentCOs = cos
	return sum, nil
}

func (m *MemoryStore) ListProjects(_ context.Context) ([]models.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Project, 0, len(m.projects))
	for _, p := range m.projects {
		out = append(out, m.computeProjectSummaryLocked(p))
	}
	return out, nil
}

func (m *MemoryStore) GetProject(_ context.Context, idOrSlug string) (models.ProjectDetail, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	idx := m.findProjectIndexLocked(idOrSlug)
	if idx < 0 {
		return models.ProjectDetail{}, ErrNotFound
	}
	p := m.computeProjectSummaryLocked(m.projects[idx])
	detail := models.ProjectDetail{
		Project:      p,
		Messages:     []models.ClientMessage{},
		ChangeOrders: []models.ChangeOrder{},
		Traces:       []models.AgentTrace{},
	}
	for _, msg := range m.messages {
		if msg.ProjectID == p.ID {
			detail.Messages = append(detail.Messages, msg)
		}
	}
	for _, co := range m.changeOrders {
		if co.ProjectID == p.ID {
			cCopy := co
			cCopy.ProjectTitle = p.Title
			cCopy.ClientName = p.ClientName
			cCopy.Reminders = m.remindersForCOLocked(co.ID)
			detail.ChangeOrders = append(detail.ChangeOrders, cCopy)
		}
	}
	sort.Slice(detail.ChangeOrders, func(i, j int) bool { return detail.ChangeOrders[i].CreatedAt.After(detail.ChangeOrders[j].CreatedAt) })
	for _, tr := range m.traces {
		if tr.ProjectID == p.ID {
			detail.Traces = append(detail.Traces, tr)
		}
	}
	sort.Slice(detail.Traces, func(i, j int) bool {
		if detail.Traces[i].CreatedAt.Equal(detail.Traces[j].CreatedAt) {
			return detail.Traces[i].StepOrder < detail.Traces[j].StepOrder
		}
		return detail.Traces[i].CreatedAt.Before(detail.Traces[j].CreatedAt)
	})
	return detail, nil
}

func (m *MemoryStore) remindersForCOLocked(coID int64) []models.Reminder {
	out := []models.Reminder{}
	for _, r := range m.reminders {
		if r.ChangeOrderID == coID {
			out = append(out, r)
		}
	}
	return out
}

func (m *MemoryStore) CreateProject(_ context.Context, p models.Project) (models.Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.ID = m.alloc("project")
	if p.Slug == "" {
		p.Slug = slugify(p.Title) + "-" + strconv.FormatInt(p.ID, 10)
	}
	if p.Status == "" {
		p.Status = "active"
	}
	p.CreatedAt = time.Now()
	if p.Deliverables == nil {
		p.Deliverables = []string{}
	}
	if p.Exclusions == nil {
		p.Exclusions = []string{}
	}
	m.projects = append([]models.Project{p}, m.projects...)
	return m.computeProjectSummaryLocked(p), nil
}

func (m *MemoryStore) UpdateProject(_ context.Context, id int64, patch models.Project) (models.Project, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.projects {
		if m.projects[i].ID == id {
			if patch.Title != "" {
				m.projects[i].Title = patch.Title
			}
			if patch.ClientName != "" {
				m.projects[i].ClientName = patch.ClientName
			}
			if patch.ClientWhatsApp != "" {
				m.projects[i].ClientWhatsApp = patch.ClientWhatsApp
			}
			if patch.ContractValue > 0 {
				m.projects[i].ContractValue = patch.ContractValue
			}
			if patch.RevisionQuota > 0 {
				m.projects[i].RevisionQuota = patch.RevisionQuota
			}
			if patch.InitialDeadline != "" {
				m.projects[i].InitialDeadline = patch.InitialDeadline
			}
			if patch.PricingMode != "" {
				m.projects[i].PricingMode = patch.PricingMode
			}
			if patch.RateRules.MinorPct > 0 || patch.RateRules.MinorFlat > 0 || patch.RateRules.HourlyRate > 0 {
				m.projects[i].RateRules = patch.RateRules
			}
			if patch.Deliverables != nil {
				m.projects[i].Deliverables = patch.Deliverables
			}
			if patch.Exclusions != nil {
				m.projects[i].Exclusions = patch.Exclusions
			}
			return m.computeProjectSummaryLocked(m.projects[i]), nil
		}
	}
	return models.Project{}, ErrNotFound
}

func (m *MemoryStore) IncrementRevisionUsed(_ context.Context, projectID int64) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.projects {
		if m.projects[i].ID == projectID {
			if m.projects[i].RevisionsUsed < m.projects[i].RevisionQuota {
				m.projects[i].RevisionsUsed++
			}
			return m.projects[i].RevisionsUsed, nil
		}
	}
	return 0, ErrNotFound
}

func (m *MemoryStore) CreateMessage(_ context.Context, msg models.ClientMessage) (models.ClientMessage, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	msg.ID = m.alloc("message")
	msg.CreatedAt = time.Now()
	m.messages = append(m.messages, msg)
	return msg, nil
}

func (m *MemoryStore) CreateTrace(_ context.Context, t models.AgentTrace) (models.AgentTrace, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t.ID = m.alloc("trace")
	if t.CreatedAt.IsZero() {
		t.CreatedAt = time.Now()
	}
	m.traces = append(m.traces, t)
	return t, nil
}

func (m *MemoryStore) CreateChangeOrder(_ context.Context, co models.ChangeOrder) (models.ChangeOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	co.ID = m.alloc("change_order")
	if co.DocumentNumber == "" {
		co.DocumentNumber = fmt.Sprintf("CO-2026-%03d", co.ID)
	}
	if co.GateDecision == "" {
		co.GateDecision = "pending"
	}
	if co.ClientStatus == "" {
		co.ClientStatus = "waiting"
	}
	co.CreatedAt = time.Now()
	m.changeOrders = append(m.changeOrders, co)
	return co, nil
}

func (m *MemoryStore) GetChangeOrder(_ context.Context, id int64) (models.ChangeOrder, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, co := range m.changeOrders {
		if co.ID == id {
			cCopy := co
			cCopy.Reminders = m.remindersForCOLocked(co.ID)
			for _, p := range m.projects {
				if p.ID == co.ProjectID {
					cCopy.ProjectTitle = p.Title
					cCopy.ClientName = p.ClientName
					break
				}
			}
			return cCopy, nil
		}
	}
	return models.ChangeOrder{}, ErrNotFound
}

func (m *MemoryStore) GetChangeOrderByToken(_ context.Context, token string) (models.ChangeOrder, models.Project, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, co := range m.changeOrders {
		if co.ApprovalToken != "" && co.ApprovalToken == token {
			cCopy := co
			cCopy.Reminders = m.remindersForCOLocked(co.ID)
			for _, p := range m.projects {
				if p.ID == co.ProjectID {
					cCopy.ProjectTitle = p.Title
					cCopy.ClientName = p.ClientName
					return cCopy, p, nil
				}
			}
			return cCopy, models.Project{}, nil
		}
	}
	return models.ChangeOrder{}, models.Project{}, ErrNotFound
}

func (m *MemoryStore) UpdateChangeOrder(_ context.Context, co models.ChangeOrder) (models.ChangeOrder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.changeOrders {
		if m.changeOrders[i].ID == co.ID {
			m.changeOrders[i] = co
			co.Reminders = m.remindersForCOLocked(co.ID)
			return co, nil
		}
	}
	return models.ChangeOrder{}, ErrNotFound
}

func (m *MemoryStore) ReplaceReminders(_ context.Context, coID int64, reminders []models.Reminder) ([]models.Reminder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kept := m.reminders[:0]
	for _, r := range m.reminders {
		if r.ChangeOrderID != coID {
			kept = append(kept, r)
		}
	}
	m.reminders = kept
	out := make([]models.Reminder, 0, len(reminders))
	for _, r := range reminders {
		r.ID = m.alloc("reminder")
		r.ChangeOrderID = coID
		m.reminders = append(m.reminders, r)
		out = append(out, r)
	}
	return out, nil
}

func (m *MemoryStore) UpdateReminderStatus(_ context.Context, id int64, status string) (models.Reminder, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.reminders {
		if m.reminders[i].ID == id {
			m.reminders[i].Status = status
			return m.reminders[i], nil
		}
	}
	return models.Reminder{}, ErrNotFound
}

func (m *MemoryStore) ListRateCards(_ context.Context) ([]models.RateCard, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.RateCard, len(m.rateCards))
	for i, rc := range m.rateCards {
		count := 0
		for _, p := range m.projects {
			if p.RateCardID != nil && *p.RateCardID == rc.ID {
				count++
			}
		}
		rc.ProjectCount = count
		out[i] = rc
	}
	return out, nil
}

func (m *MemoryStore) GetRateCard(_ context.Context, id int64) (models.RateCard, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, rc := range m.rateCards {
		if rc.ID == id {
			return rc, nil
		}
	}
	return models.RateCard{}, ErrNotFound
}

func (m *MemoryStore) CreateRateCard(_ context.Context, rc models.RateCard) (models.RateCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rc.ID = m.alloc("rate_card")
	rc.CreatedAt = time.Now()
	if rc.IsDefault {
		for i := range m.rateCards {
			m.rateCards[i].IsDefault = false
		}
	}
	m.rateCards = append(m.rateCards, rc)
	return rc, nil
}

func (m *MemoryStore) UpdateRateCard(_ context.Context, id int64, rc models.RateCard) (models.RateCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.rateCards {
		if m.rateCards[i].ID == id {
			rc.ID = id
			rc.CreatedAt = m.rateCards[i].CreatedAt
			if rc.ServiceName == "" {
				rc.ServiceName = m.rateCards[i].ServiceName
			}
			m.rateCards[i] = rc
			return rc, nil
		}
	}
	return models.RateCard{}, ErrNotFound
}

func (m *MemoryStore) DeleteRateCard(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.rateCards {
		if m.rateCards[i].ID == id {
			m.rateCards = append(m.rateCards[:i], m.rateCards[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) ResetDefaultRateCards(_ context.Context) ([]models.RateCard, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rateCards = DefaultRateCards()
	out := make([]models.RateCard, len(m.rateCards))
	copy(out, m.rateCards)
	return out, nil
}

func (m *MemoryStore) ListCalendarSlots(_ context.Context) ([]models.CalendarSlot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.CalendarSlot, len(m.calendarSlots))
	copy(out, m.calendarSlots)
	return out, nil
}

func (m *MemoryStore) CreateCalendarSlot(_ context.Context, s models.CalendarSlot) (models.CalendarSlot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s.ID = m.alloc("slot")
	if s.Source == "" {
		s.Source = "demo_schedule"
	}
	m.calendarSlots = append(m.calendarSlots, s)
	return s, nil
}

func (m *MemoryStore) DeleteCalendarSlot(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.calendarSlots {
		if m.calendarSlots[i].ID == id {
			m.calendarSlots = append(m.calendarSlots[:i], m.calendarSlots[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) ListNotifications(_ context.Context) ([]models.Notification, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]models.Notification, len(m.notifications))
	copy(out, m.notifications)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

func (m *MemoryStore) CreateNotification(_ context.Context, n models.Notification) (models.Notification, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n.ID = m.alloc("notification")
	n.CreatedAt = time.Now()
	m.notifications = append([]models.Notification{n}, m.notifications...)
	return n, nil
}

func (m *MemoryStore) MarkNotificationRead(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.notifications {
		if m.notifications[i].ID == id {
			m.notifications[i].IsRead = true
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) MarkAllNotificationsRead(_ context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.notifications {
		m.notifications[i].IsRead = true
	}
	return nil
}

func (m *MemoryStore) GetSettings(_ context.Context) (models.WorkspaceSettings, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings, nil
}

func (m *MemoryStore) UpdateSettings(_ context.Context, s models.WorkspaceSettings) (models.WorkspaceSettings, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s.FullName != "" {
		m.settings.FullName = s.FullName
	}
	if s.StudioName != "" {
		m.settings.StudioName = s.StudioName
	}
	if s.Email != "" {
		m.settings.Email = s.Email
	}
	if s.WhatsAppBusiness != "" {
		m.settings.WhatsAppBusiness = s.WhatsAppBusiness
	}
	if s.Timezone != "" {
		m.settings.Timezone = s.Timezone
	}
	if s.DefaultPaymentTerms != "" {
		m.settings.DefaultPaymentTerms = s.DefaultPaymentTerms
	}
	m.settings.AvatarURL = s.AvatarURL
	m.settings.StudioLogoURL = s.StudioLogoURL
	m.settings.GoogleCalendarConnected = s.GoogleCalendarConnected
	return m.settings, nil
}

func (m *MemoryStore) RegisterUser(_ context.Context, u models.User, passwordHash string) (models.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	email := strings.ToLower(strings.TrimSpace(u.Email))
	for _, existing := range m.users {
		if strings.ToLower(existing.user.Email) == email {
			return models.User{}, fmt.Errorf("email sudah terdaftar")
		}
	}
	u.ID = m.alloc("user")
	u.Email = email
	u.CreatedAt = time.Now()
	m.users = append(m.users, userRecord{user: u, hash: passwordHash})
	return u, nil
}

func (m *MemoryStore) FindUserByEmail(_ context.Context, email string) (models.User, string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	email = strings.ToLower(strings.TrimSpace(email))
	for _, rec := range m.users {
		if strings.ToLower(rec.user.Email) == email {
			return rec.user, rec.hash, nil
		}
	}
	return models.User{}, "", ErrNotFound
}

func (m *MemoryStore) GetDemoUser(_ context.Context) (models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, rec := range m.users {
		if rec.user.IsDemo {
			return rec.user, nil
		}
	}
	return models.User{}, ErrNotFound
}

func (m *MemoryStore) CreateMediaAsset(_ context.Context, a models.MediaAsset) (models.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a.ID = m.alloc("media_asset")
	a.CreatedAt = time.Now()
	m.mediaAssets = append(m.mediaAssets, a)
	return a, nil
}

func (m *MemoryStore) ListMediaAssets(_ context.Context, projectID *int64, folder string) ([]models.MediaAsset, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []models.MediaAsset{}
	for _, a := range m.mediaAssets {
		if projectID != nil && (a.ProjectID == nil || *a.ProjectID != *projectID) {
			continue
		}
		if folder != "" && a.Folder != folder {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (m *MemoryStore) DeleteMediaAsset(_ context.Context, id int64) (models.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, a := range m.mediaAssets {
		if a.ID == id {
			m.mediaAssets = append(m.mediaAssets[:i], m.mediaAssets[i+1:]...)
			return a, nil
		}
	}
	return models.MediaAsset{}, ErrNotFound
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 36 {
		out = strings.Trim(out[:36], "-")
	}
	if out == "" {
		return "proyek"
	}
	return out
}
