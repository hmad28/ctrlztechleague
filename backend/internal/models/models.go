package models

import "time"

// RateRules defines deterministic fee rules for a service rate card.
type RateRules struct {
	MinorPct      float64 `json:"minor_pct"`
	ModeratePct   float64 `json:"moderate_pct"`
	MajorPct      float64 `json:"major_pct"`
	MinorFlat     int64   `json:"minor_flat"`
	ModerateFlat  int64   `json:"moderate_flat"`
	MajorFlat     int64   `json:"major_flat"`
	HourlyRate    int64   `json:"hourly_rate"`
	DailyRate     int64   `json:"daily_rate"`
	MinorExample  string  `json:"minor_example,omitempty"`
	ModExample    string  `json:"moderate_example,omitempty"`
	MajorExample  string  `json:"major_example,omitempty"`
}

type RateCard struct {
	ID           int64     `json:"id"`
	ServiceName  string    `json:"service_name"`
	PricingMode  string    `json:"pricing_mode"` // complexity_percent | complexity_flat | effort_rate
	Rules        RateRules `json:"rules"`
	IsDefault    bool      `json:"is_default"`
	ProjectCount int       `json:"project_count"`
	CreatedAt    time.Time `json:"created_at"`
}

type Project struct {
	ID              int64     `json:"id"`
	Slug            string    `json:"slug"`
	RateCardID      *int64    `json:"rate_card_id"`
	RateCardName    string    `json:"rate_card_name,omitempty"`
	Title           string    `json:"title"`
	ClientName      string    `json:"client_name"`
	ClientWhatsApp  string    `json:"client_whatsapp"`
	Category        string    `json:"category"`
	RawBrief        string    `json:"raw_brief"`
	Deliverables    []string  `json:"deliverables"`
	Exclusions      []string  `json:"exclusions"`
	RevisionQuota   int       `json:"revision_quota"`
	RevisionsUsed   int       `json:"revisions_used"`
	PricingMode     string    `json:"pricing_mode"`
	RateRules       RateRules `json:"rate_rules"`
	HourlyRate      int64     `json:"hourly_rate"`
	InitialDeadline string    `json:"initial_deadline"` // YYYY-MM-DD
	ContractValue   int64     `json:"contract_value"`
	Status          string    `json:"status"` // active | archived
	CreatedAt       time.Time `json:"created_at"`

	// Computed summary fields for /projects dashboard
	OutOfScopeCount  int    `json:"out_of_scope_count,omitempty"`
	PendingFee       int64  `json:"pending_fee,omitempty"`
	ProtectedRevenue int64  `json:"protected_revenue,omitempty"`
	DashboardStatus  string `json:"dashboard_status,omitempty"` // needs_approval | safe
}

type ClientMessage struct {
	ID             int64     `json:"id"`
	ProjectID      int64     `json:"project_id"`
	Sender         string    `json:"sender"`  // client | freelancer
	Channel        string    `json:"channel"` // web_demo | wa_paste | wa_cloud_api
	Content        string    `json:"content"`
	Classification *string   `json:"classification"` // IN_SCOPE | GRAY_AREA | OUT_OF_SCOPE | null
	Reasoning      string    `json:"reasoning"`
	ExternalMsgID  *string   `json:"external_msg_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type ChangeOrder struct {
	ID                int64      `json:"id"`
	ProjectID         int64      `json:"project_id"`
	ProjectTitle      string     `json:"project_title,omitempty"`
	ClientName        string     `json:"client_name,omitempty"`
	SourceMessageID   *int64     `json:"source_message_id"`
	DocumentNumber    string     `json:"document_number"`
	Summary           string     `json:"summary"`
	ComplexityTier    string     `json:"complexity_tier"` // minor | moderate | major
	EstimatedHours    float64    `json:"estimated_hours"`
	AdditionalFee     int64      `json:"additional_fee"`
	ProposedDeadline  string     `json:"proposed_deadline"` // YYYY-MM-DD
	Tone              string     `json:"tone"`              // warm | neutral | firm
	DraftedMessage    string     `json:"drafted_message"`
	GateDecision      string     `json:"gate_decision"` // pending | approved_to_bill | waived_goodwill | clarify
	ApprovalToken     string     `json:"approval_token"`
	ApprovalURL       string     `json:"approval_url,omitempty"`
	WhatsAppURL       string     `json:"whatsapp_url,omitempty"`
	ClientStatus      string     `json:"client_status"` // waiting | accepted | declined
	ClientNote        string     `json:"client_note"`
	ClientRespondedAt *time.Time `json:"client_responded_at"`
	CreatedAt         time.Time  `json:"created_at"`
	Reminders         []Reminder `json:"reminders,omitempty"`
}

type AgentTrace struct {
	ID        int64          `json:"id"`
	ProjectID int64          `json:"project_id"`
	MessageID *int64         `json:"message_id"`
	StepOrder int            `json:"step_order"`
	ToolName  string         `json:"tool_name"`
	Input     map[string]any `json:"input"`
	Output    map[string]any `json:"output"`
	Status    string         `json:"status"` // done | waiting_approval | skipped | error
	Duration  int            `json:"duration_ms"`
	CreatedAt time.Time      `json:"created_at"`
}

type Reminder struct {
	ID            int64     `json:"id"`
	ChangeOrderID int64     `json:"change_order_id"`
	ScheduledFor  time.Time `json:"scheduled_for"`
	Label         string    `json:"label"` // H+1, H+3, H+7
	DraftMessage  string    `json:"draft_message"`
	Status        string    `json:"status"` // scheduled | sent_approved | cancelled
}

type CalendarSlot struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD
	Source    string `json:"source"`     // demo_schedule | google_calendar
}

type Notification struct {
	ID          int64     `json:"id"`
	ProjectID   *int64    `json:"project_id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	Kind        string    `json:"kind"` // alert | info | success
	ActionLabel string    `json:"action_label"`
	ActionHref  string    `json:"action_href"`
	IsRead      bool      `json:"is_read"`
	CreatedAt   time.Time `json:"created_at"`
}

type WorkspaceSettings struct {
	FullName                string `json:"full_name"`
	StudioName              string `json:"studio_name"`
	Email                   string `json:"email"`
	WhatsAppBusiness        string `json:"whatsapp_business"`
	Timezone                string `json:"timezone"`
	DefaultPaymentTerms     string `json:"default_payment_terms"`
	AvatarURL               string `json:"avatar_url"`
	AvatarKey               string `json:"-"`
	StudioLogoURL           string `json:"studio_logo_url"`
	StudioLogoKey           string `json:"-"`
	GoogleCalendarConnected bool   `json:"google_calendar_connected"`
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

type User struct {
	ID         int64     `json:"id"`
	FullName   string    `json:"full_name"`
	StudioName string    `json:"studio_name"`
	Email      string    `json:"email"`
	IsDemo     bool      `json:"is_demo"`
	CreatedAt  time.Time `json:"created_at"`
}

type ProjectDetail struct {
	Project      Project         `json:"project"`
	Messages     []ClientMessage `json:"messages"`
	ChangeOrders []ChangeOrder   `json:"change_orders"`
	Traces       []AgentTrace    `json:"traces"`
}

type DashboardSummary struct {
	ActiveProjects   int           `json:"active_projects"`
	OutOfScopeItems  int           `json:"out_of_scope_items"`
	RevenueProtected int64         `json:"revenue_protected"`
	SafeProjects     int           `json:"safe_projects"`
	PendingProjects  int           `json:"pending_projects"`
	ApprovedCOs      int           `json:"approved_cos"`
	WaitingClientCOs int           `json:"waiting_client_cos"`
	ScopeUtilization float64       `json:"scope_utilization"`
	Projects         []Project     `json:"projects"`
	RecentCOs        []ChangeOrder `json:"recent_change_orders"`
}

type PublicApprovalView struct {
	DocumentNumber   string     `json:"document_number"`
	IssuedAt         time.Time  `json:"issued_at"`
	StudioName       string     `json:"studio_name"`
	FreelancerName   string     `json:"freelancer_name"`
	ProjectTitle     string     `json:"project_title"`
	ClientName       string     `json:"client_name"`
	ContractValue    int64      `json:"contract_value"`
	RevisionQuota    int        `json:"revision_quota"`
	RevisionsUsed    int        `json:"revisions_used"`
	InitialDeadline  string     `json:"initial_deadline"`
	Summary          string     `json:"summary"`
	ComplexityTier   string     `json:"complexity_tier"`
	EstimatedHours   float64    `json:"estimated_hours"`
	AdditionalFee    int64      `json:"additional_fee"`
	ProposedDeadline string     `json:"proposed_deadline"`
	DelayDays        int        `json:"delay_days"`
	PaymentTerms     string     `json:"payment_terms"`
	ClientStatus     string     `json:"client_status"`
	ClientNote       string     `json:"client_note"`
	RespondedAt      *time.Time `json:"client_responded_at"`
	PDFURL           string     `json:"pdf_url"`
}

type ScopeExtractionResult struct {
	Deliverables    []string `json:"deliverables"`
	Exclusions      []string `json:"exclusions"`
	RevisionQuota   int      `json:"revision_quota"`
	InitialDeadline string   `json:"initial_deadline"`
	SuggestedValue  int64    `json:"suggested_value"`
	Summary         string   `json:"summary"`
	Source          string   `json:"source"` // gemini | deterministic
}
