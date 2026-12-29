export interface RateRules {
	minor_pct: number;
	moderate_pct: number;
	major_pct: number;
	minor_flat: number;
	moderate_flat: number;
	major_flat: number;
	hourly_rate: number;
	daily_rate: number;
	minor_example?: string;
	moderate_example?: string;
	major_example?: string;
}

export interface RateCard {
	id: number;
	service_name: string;
	pricing_mode: 'complexity_percent' | 'complexity_flat' | 'effort_rate';
	rules: RateRules;
	is_default: boolean;
	project_count: number;
	created_at?: string;
}

export interface Project {
	id: number;
	slug: string;
	rate_card_id: number | null;
	rate_card_name?: string;
	title: string;
	client_name: string;
	client_whatsapp: string;
	category: string;
	raw_brief: string;
	deliverables: string[];
	exclusions: string[];
	revision_quota: number;
	revisions_used: number;
	pricing_mode: 'complexity_percent' | 'complexity_flat' | 'effort_rate';
	rate_rules: RateRules;
	hourly_rate: number;
	initial_deadline: string;
	contract_value: number;
	status: string;
	created_at: string;
	out_of_scope_count?: number;
	pending_fee?: number;
	protected_revenue?: number;
	dashboard_status?: 'needs_approval' | 'safe';
}

export interface ClientMessage {
	id: number;
	project_id: number;
	sender: 'client' | 'freelancer';
	channel: 'web_demo' | 'wa_paste' | 'wa_cloud_api';
	content: string;
	classification: 'IN_SCOPE' | 'GRAY_AREA' | 'OUT_OF_SCOPE' | null;
	reasoning: string;
	created_at: string;
}

export interface Reminder {
	id: number;
	change_order_id: number;
	scheduled_for: string;
	label: string;
	draft_message: string;
	status: 'scheduled' | 'sent_approved' | 'cancelled';
}

export interface ChangeOrder {
	id: number;
	project_id: number;
	project_title?: string;
	client_name?: string;
	source_message_id: number | null;
	document_number: string;
	summary: string;
	complexity_tier: 'minor' | 'moderate' | 'major';
	estimated_hours: number;
	additional_fee: number;
	proposed_deadline: string;
	tone: 'warm' | 'neutral' | 'firm';
	drafted_message: string;
	gate_decision: 'pending' | 'approved_to_bill' | 'waived_goodwill' | 'clarify';
	approval_token: string;
	approval_url?: string;
	whatsapp_url?: string;
	client_status: 'waiting' | 'accepted' | 'declined';
	client_note: string;
	client_responded_at: string | null;
	created_at: string;
	reminders?: Reminder[];
}

export interface AgentTrace {
	id: number;
	project_id: number;
	message_id: number | null;
	step_order: number;
	tool_name: string;
	input: Record<string, unknown>;
	output: Record<string, unknown>;
	status: 'done' | 'waiting_approval' | 'skipped' | 'error';
	duration_ms: number;
	created_at: string;
}

export interface ProjectDetail {
	project: Project;
	messages: ClientMessage[];
	change_orders: ChangeOrder[];
	traces: AgentTrace[];
}

export interface DashboardSummary {
	active_projects: number;
	out_of_scope_items: number;
	revenue_protected: number;
	safe_projects: number;
	pending_projects: number;
	approved_cos: number;
	waiting_client_cos: number;
	scope_utilization: number;
	projects: Project[];
	recent_change_orders: ChangeOrder[];
}

export interface CalendarSlot {
	id: number;
	title: string;
	start_date: string;
	end_date: string;
	source: string;
}

export interface NotificationItem {
	id: number;
	project_id: number | null;
	title: string;
	body: string;
	kind: 'alert' | 'info' | 'success';
	action_label: string;
	action_href: string;
	is_read: boolean;
	created_at: string;
}

export interface WorkspaceSettings {
	full_name: string;
	studio_name: string;
	email: string;
	whatsapp_business: string;
	timezone: string;
	default_payment_terms: string;
	avatar_url: string;
	studio_logo_url: string;
	google_calendar_connected: boolean;
}

export interface User {
	id: number;
	full_name: string;
	studio_name: string;
	email: string;
	is_demo: boolean;
	created_at?: string;
}

export interface PublicApprovalView {
	document_number: string;
	issued_at: string;
	studio_name: string;
	freelancer_name: string;
	project_title: string;
	client_name: string;
	contract_value: number;
	revision_quota: number;
	revisions_used: number;
	initial_deadline: string;
	summary: string;
	complexity_tier: string;
	estimated_hours: number;
	additional_fee: number;
	proposed_deadline: string;
	delay_days: number;
	payment_terms: string;
	client_status: 'waiting' | 'accepted' | 'declined';
	client_note: string;
	client_responded_at: string | null;
	pdf_url: string;
}

export interface ScopeExtractionResult {
	deliverables: string[];
	exclusions: string[];
	revision_quota: number;
	initial_deadline: string;
	suggested_value: number;
	summary: string;
	source: string;
}

export interface MediaAsset {
	id: number;
	bucket: string;
	object_key: string;
	public_url: string;
	folder: string;
	original_name: string;
	content_type: string;
	size_bytes: number;
	project_id?: number | null;
	created_at: string;
}
