package responses

import (
	"time"

	"github.com/google/uuid"
)

type TicketEventBrief struct {
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	Slug            string    `json:"slug"`
	EventType       string    `json:"event_type"`
	VenueName       string    `json:"venue_name,omitempty"`
	VenueAddress    string    `json:"venue_address,omitempty"`
	VenueCity       string    `json:"venue_city,omitempty"`
	VenueCountry    string    `json:"venue_country,omitempty"`
	VirtualURL      string    `json:"virtual_url,omitempty"`
	VirtualPlatform string    `json:"virtual_platform,omitempty"`
	BannerURL       string    `json:"banner_url,omitempty"`
	ThumbnailURL    string    `json:"thumbnail_url,omitempty"`
	StartAt         time.Time `json:"start_at"`
	EndAt           time.Time `json:"end_at"`
	Timezone        string    `json:"timezone"`
	Status          string    `json:"status"`
}

type TicketResponse struct {
	ID           uuid.UUID  `json:"id"`
	OrderID      uuid.UUID  `json:"order_id"`
	OrderItemID  uuid.UUID  `json:"order_item_id"`
	TicketTypeID uuid.UUID  `json:"ticket_type_id"`
	EventID      uuid.UUID  `json:"event_id"`
	OccurrenceID *uuid.UUID `json:"occurrence_id,omitempty"`
	UserID       uuid.UUID  `json:"user_id"`

	Code string `json:"code"`

	TicketTypeName string            `json:"ticket_type_name,omitempty"`
	UnitPriceMinor int64             `json:"unit_price_minor,omitempty"`
	Currency       string            `json:"currency,omitempty"`
	Event          *TicketEventBrief `json:"event,omitempty"`

	HolderName  string `json:"holder_name"`
	HolderEmail string `json:"holder_email,omitempty"`
	HolderPhone string `json:"holder_phone,omitempty"`

	Status string `json:"status"`

	IssuedAt     time.Time  `json:"issued_at"`
	UsedAt       *time.Time `json:"used_at,omitempty"`
	ScanLocation string     `json:"scan_location,omitempty"`

	TransferCount int `json:"transfer_count"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TicketWithQRResponse is returned at issuance so the user can download the QR.
type TicketWithQRResponse struct {
	TicketResponse
	QRPayload string `json:"qr_payload"`
}

type TicketCheckInResponse struct {
	Ticket      TicketResponse `json:"ticket"`
	CheckedInAt time.Time      `json:"checked_in_at"`
	ScannedBy   uuid.UUID      `json:"scanned_by"`
}
