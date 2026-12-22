package models

import (
	"encoding/json"
	"time"
)

// PricingMode menentukan cara perhitungan tambahan biaya dari Rate Card proyek.
const (
	PricingComplexityPercent = "complexity_percent"
	PricingComplexityFlat    = "complexity_flat"
	PricingEffortRate        = "effort_rate"
)

// Classification label untuk hasil tool classify_request.
const (
	ClassInScope    = "IN_SCOPE"
	ClassGrayArea   = "GRAY_AREA"
	ClassOutOfScope = "OUT_OF_SCOPE"
)

// ComplexityTier tingkat perubahan pada change_orders.
const (
	TierMinor    = "minor"
	TierModerate = "moderate"
	TierMajor    = "major"
)

// GateDecision keputusan manusia pada Approval Gate.
const (
	DecisionPending       = "pending"
	DecisionApprovedBill  = "approved_to_bill"
	DecisionWaivedGoodwill = "waived_goodwill"
	DecisionClarify       = "clarify"
)

type RateRules struct {
	MinorPct     float64 `json:"minor_pct,omitempty"`
	ModeratePct  float64 `json:"moderate_pct,omitempty"`
	MajorPct     float64 `json:"major_pct,omitempty"`
	MinorFlat    int64   `json:"minor_flat,omitempty"`
	ModerateFlat int64   `json:"moderate_flat,omitempty"`
	MajorFlat    int64   `json:"major_flat,omitempty"`
	HourlyRate   int64   `json:"hourly_rate,omitempty"`
	DailyRate    int64   `json:"daily_rate,omitempty"`
}

type RateCard struct {
	ID          int64     `json:"id"`
	ServiceName string    `json:"service_name"`
	PricingMode string    `json:"pricing_mode"`
	Rules       RateRules `json:"rules"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

type BusySlot struct {
	Date      string `json:"date"`
	Label     string `json:"label"`
	HoursBusy int    `json:"hours_busy"`
}

type StudioProfile struct {
	ID                int64      `json:"id"`
	Slug              string     `json:"slug"`
	StudioName        string     `json:"studio_name"`
	OwnerName         string     `json:"owner_name"`
	Email             string     `json:"email"`
	WhatsApp          string     `json:"whatsapp"`
	Timezone          string     `json:"timezone"`
	PaymentTerms      string     `json:"payment_terms"`
	AvatarURL         string     `json:"avatar_url"`
	AvatarKey         string     `json:"-"`
	LogoURL           string     `json:"logo_url"`
	LogoKey           string     `json:"-"`
	CalendarConnected bool       `json:"calendar_connected"`
	BusySlots         []BusySlot `json:"busy_slots"`
	CreatedAt         time.Time  `json:"created_at"`
}

type Project struct {
	ID              int64      `json:"id"`
	Slug            *string    `json:"slug,omitempty"`
	IsDemo          bool       `json:"is_demo"`
	RateCardID      *int64     `json:"rate_card_id,omitempty"`
	Title           string     `json:"title"`
	ClientName      string     `json:"client_name"`
	ClientWhatsApp  string     `json:"client_whatsapp"`
	Category        string     `json:"category"`
	RawBrief        string     `json:"raw_brief"`
	BriefFileURL    string     `json:"brief_file_url,omitempty"`
	BriefFileKey    string     `json:"-"`
	Deliverables    []string   `json:"deliverables"`
	ExcludedItems   []string   `json:"excluded_items"`
	RevisionQuota   int        `json:"revision_quota"`
	RevisionsUsed   int        `json:"revisions_used"`
	PricingMode     string     `json:"pricing_mode"`
	RateRules       RateRules  `json:"rate_rules"`
	HourlyRate      int64      `json:"hourly_rate"`
	InitialDeadline *string    `json:"initial_deadline,omitempty"` // YYYY-MM-DD
	ContractValue   int64      `json:"contract_value"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ProjectListItem struct {
	Project
	PendingApprovals int64 `json:"pending_approvals"`
	AcceptedOrders   int64 `json:"accepted_orders"`
	RevenueProtected int64 `json:"revenue_protected"`
}

type DashboardMetrics struct {
	ActiveProjects   int   `json:"active_projects"`
	ScopeCreepCount  int   `json:"scope_creep_count"`
	PendingApprovals int   `json:"pending_approvals"`
	RevenueProtected int64 `json:"revenue_protected"`
}

type ClientMessage struct {
	ID             int64     `json:"id"`
	ProjectID      int64     `json:"project_id"`
	Sender         string    `json:"sender"`
	Channel        string    `json:"channel"`
	Content        string    `json:"content"`
	AttachmentURL  string    `json:"attachment_url,omitempty"`
	AttachmentKey  string    `json:"-"`
	Classification *string   `json:"classification,omitempty"`
	Reasoning      *string   `json:"reasoning,omitempty"`
	ExternalMsgID  *string   `json:"external_msg_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type MediaAsset struct {
	ID           int64     `json:"id"`
	Bucket       string    `json:"bucket"`
	ObjectKey    string    `json:"object_key"`
	PublicURL    string    `json:"public_url"`
	Folder       string    `json:"folder"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	ProjectID    *int64    `json:"project_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type ChangeOrder struct {
	ID                int64      `json:"id"`
	ProjectID         int64      `json:"project_id"`
	SourceMessageID   *int64     `json:"source_message_id,omitempty"`
	DocumentNumber    *string    `json:"document_number,omitempty"`
	Summary           string     `json:"summary"`
	ComplexityTier    *string    `json:"complexity_tier,omitempty"`
	EstimatedHours    float64    `json:"estimated_hours"`
	AdditionalFee     int64      `json:"additional_fee"`
	ProposedDeadline  *string    `json:"proposed_deadline,omitempty"` // YYYY-MM-DD
	Tone              *string    `json:"tone,omitempty"`
	DraftedMessage    *string    `json:"drafted_message,omitempty"`
	GateDecision      string     `json:"gate_decision"`
	ApprovalToken     *string    `json:"approval_token,omitempty"`
	ApprovalURL       string     `json:"approval_url,omitempty"`
	WhatsAppURL       string     `json:"whatsapp_url,omitempty"`
	PDFURL            string     `json:"pdf_url,omitempty"`
	ClientStatus      string     `json:"client_status"`
	ClientNote        *string    `json:"client_note,omitempty"`
	ClientRespondedAt *time.Time `json:"client_responded_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type AgentTrace struct {
	ID         int64           `json:"id"`
	ProjectID  int64           `json:"project_id"`
	MessageID  *int64          `json:"message_id,omitempty"`
	StepOrder  int             `json:"step_order"`
	ToolName   string          `json:"tool_name"`
	InputJSON  json.RawMessage `json:"input_json,omitempty"`
	OutputJSON json.RawMessage `json:"output_json,omitempty"`
	Status     string          `json:"status"`
	DurationMS int             `json:"duration_ms"`
	CreatedAt  time.Time       `json:"created_at"`
}

type Reminder struct {
	ID            int64     `json:"id"`
	ChangeOrderID int64     `json:"change_order_id"`
	ScheduledFor  time.Time `json:"scheduled_for"`
	DraftMessage  string    `json:"draft_message"`
	Status        string    `json:"status"`
}

type Notification struct {
	ID            int64     `json:"id"`
	ProjectID     *int64    `json:"project_id,omitempty"`
	ChangeOrderID *int64    `json:"change_order_id,omitempty"`
	Kind          string    `json:"kind"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	IsRead        bool      `json:"is_read"`
	CreatedAt     time.Time `json:"created_at"`
}

// PublicApprovalView hanya menampilkan info yang aman untuk klien tanpa membocorkan chat internal.
type PublicApprovalView struct {
	StudioName        string     `json:"studio_name"`
	OwnerName         string     `json:"owner_name"`
	PaymentTerms      string     `json:"payment_terms"`
	DocumentNumber    string     `json:"document_number"`
	IssuedAt          time.Time  `json:"issued_at"`
	ProjectTitle      string     `json:"project_title"`
	ClientName        string     `json:"client_name"`
	RevisionQuota     int        `json:"revision_quota"`
	RevisionsUsed     int        `json:"revisions_used"`
	InitialDeadline   *string    `json:"initial_deadline,omitempty"`
	Deliverables      []string   `json:"deliverables"`
	Summary           string     `json:"summary"`
	ComplexityTier    *string    `json:"complexity_tier,omitempty"`
	EstimatedHours    float64    `json:"estimated_hours"`
	AdditionalFee     int64      `json:"additional_fee"`
	ProposedDeadline  *string    `json:"proposed_deadline,omitempty"`
	ClientStatus      string     `json:"client_status"`
	ClientNote        *string    `json:"client_note,omitempty"`
	ClientRespondedAt *time.Time `json:"client_responded_at,omitempty"`
	PDFURL            string     `json:"pdf_url"`
}

type ExtractedScope struct {
	Title           string   `json:"title"`
	Category        string   `json:"category"`
	Deliverables    []string `json:"deliverables"`
	RevisionQuota   int      `json:"revision_quota"`
	ExcludedItems   []string `json:"excluded_items"`
	InitialDeadline string   `json:"initial_deadline"` // YYYY-MM-DD
	ContractValue   int64    `json:"contract_value"`
	Summary         string   `json:"summary"`
}
