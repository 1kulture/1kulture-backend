package responses

import (
	"time"

	"github.com/google/uuid"
)

type EventInquiryResponse struct {
	ID             uuid.UUID  `json:"id"`
	EventID        uuid.UUID  `json:"event_id"`
	UserID         uuid.UUID  `json:"user_id"`
	Name           string     `json:"name"`
	Email          string     `json:"email"`
	Phone          string     `json:"phone,omitempty"`
	Subject        string     `json:"subject"`
	Message        string     `json:"message"`
	Status         string     `json:"status"`
	OrganizerReply string     `json:"organizer_reply,omitempty"`
	RepliedAt      *time.Time `json:"replied_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type EventReportResponse struct {
	ID         uuid.UUID  `json:"id"`
	EventID    uuid.UUID  `json:"event_id"`
	ReporterID uuid.UUID  `json:"reporter_id"`
	TicketID   *uuid.UUID `json:"ticket_id,omitempty"`
	Reason     string     `json:"reason"`
	Details    string     `json:"details"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}

type SupportTicketResponse struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Reference string     `json:"reference"`
	Category  string     `json:"category"`
	Subject   string     `json:"subject"`
	Message   string     `json:"message"`
	OrderID   *uuid.UUID `json:"order_id,omitempty"`
	EventID   *uuid.UUID `json:"event_id,omitempty"`
	Status    string     `json:"status"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type HostDashboardResponse struct {
	TotalEvents           int64           `json:"total_events"`
	PublishedEvents       int64           `json:"published_events"`
	DraftEvents           int64           `json:"draft_events"`
	TotalOrders           int64           `json:"total_orders"`
	PaidOrders            int64           `json:"paid_orders"`
	TotalTicketsSold      int64           `json:"total_tickets_sold"`
	GrossRevenueMinor     int64           `json:"gross_revenue_minor"`
	PlatformFeeMinor      int64           `json:"platform_fee_minor"`
	NetRevenueMinor       int64           `json:"net_revenue_minor"`
	EscrowHeldMinor       int64           `json:"escrow_held_minor"`
	AvailableBalanceMinor int64           `json:"available_balance_minor"`
	PaidOutMinor          int64           `json:"paid_out_minor"`
	Currency              string          `json:"currency"`
	RecentOrders          []OrderResponse `json:"recent_orders"`
}
