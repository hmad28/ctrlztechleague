package store

import (
	"context"
	"errors"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

var ErrNotFound = errors.New("not found")

// Repository abstracts persistence across PostgreSQL (pgx) and in-memory demo mode.
type Repository interface {
	Mode() string // "postgres" | "memory"

	GetDashboardSummary(ctx context.Context) (models.DashboardSummary, error)
	ListProjects(ctx context.Context) ([]models.Project, error)
	GetProject(ctx context.Context, idOrSlug string) (models.ProjectDetail, error)
	CreateProject(ctx context.Context, p models.Project) (models.Project, error)
	UpdateProject(ctx context.Context, id int64, patch models.Project) (models.Project, error)
	IncrementRevisionUsed(ctx context.Context, projectID int64) (int, error)

	CreateMessage(ctx context.Context, m models.ClientMessage) (models.ClientMessage, error)
	CreateTrace(ctx context.Context, t models.AgentTrace) (models.AgentTrace, error)
	CreateChangeOrder(ctx context.Context, co models.ChangeOrder) (models.ChangeOrder, error)
	GetChangeOrder(ctx context.Context, id int64) (models.ChangeOrder, error)
	GetChangeOrderByToken(ctx context.Context, token string) (models.ChangeOrder, models.Project, error)
	UpdateChangeOrder(ctx context.Context, co models.ChangeOrder) (models.ChangeOrder, error)
	ReplaceReminders(ctx context.Context, coID int64, reminders []models.Reminder) ([]models.Reminder, error)
	UpdateReminderStatus(ctx context.Context, id int64, status string) (models.Reminder, error)

	ListRateCards(ctx context.Context) ([]models.RateCard, error)
	GetRateCard(ctx context.Context, id int64) (models.RateCard, error)
	CreateRateCard(ctx context.Context, rc models.RateCard) (models.RateCard, error)
	UpdateRateCard(ctx context.Context, id int64, rc models.RateCard) (models.RateCard, error)
	DeleteRateCard(ctx context.Context, id int64) error
	ResetDefaultRateCards(ctx context.Context) ([]models.RateCard, error)

	ListCalendarSlots(ctx context.Context) ([]models.CalendarSlot, error)
	CreateCalendarSlot(ctx context.Context, s models.CalendarSlot) (models.CalendarSlot, error)
	DeleteCalendarSlot(ctx context.Context, id int64) error

	ListNotifications(ctx context.Context) ([]models.Notification, error)
	CreateNotification(ctx context.Context, n models.Notification) (models.Notification, error)
	MarkNotificationRead(ctx context.Context, id int64) error
	MarkAllNotificationsRead(ctx context.Context) error

	GetSettings(ctx context.Context) (models.WorkspaceSettings, error)
	UpdateSettings(ctx context.Context, s models.WorkspaceSettings) (models.WorkspaceSettings, error)

	CreateMediaAsset(ctx context.Context, a models.MediaAsset) (models.MediaAsset, error)
	ListMediaAssets(ctx context.Context, projectID *int64, folder string) ([]models.MediaAsset, error)
	DeleteMediaAsset(ctx context.Context, id int64) (models.MediaAsset, error)

	RegisterUser(ctx context.Context, u models.User, passwordHash string) (models.User, error)
	FindUserByEmail(ctx context.Context, email string) (models.User, string, error)
	GetDemoUser(ctx context.Context) (models.User, error)
}
