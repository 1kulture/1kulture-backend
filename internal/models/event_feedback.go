package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventInquiry struct {
	BaseModel
	EventID        uuid.UUID  `gorm:"type:uuid;not null;index" json:"event_id"`
	UserID         uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Name           string     `gorm:"size:200;not null" json:"name"`
	Email          string     `gorm:"size:255;not null" json:"email"`
	Phone          string     `gorm:"size:30" json:"phone,omitempty"`
	Subject        string     `gorm:"size:255;not null" json:"subject"`
	Message        string     `gorm:"type:text;not null" json:"message"`
	Status         string     `gorm:"size:30;not null;default:'open';index" json:"status"` // open | replied | closed
	OrganizerReply string     `gorm:"type:text" json:"organizer_reply,omitempty"`
	RepliedAt      *time.Time `json:"replied_at,omitempty"`

	Event Event `gorm:"foreignKey:EventID" json:"-"`
	User  User  `gorm:"foreignKey:UserID" json:"-"`
}

func (e *EventInquiry) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.Status == "" {
		e.Status = "open"
	}
	return nil
}

type EventReport struct {
	BaseModel
	EventID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"event_id"`
	ReporterID uuid.UUID  `gorm:"type:uuid;not null;index" json:"reporter_id"`
	TicketID   *uuid.UUID `gorm:"type:uuid;index" json:"ticket_id,omitempty"`
	Reason     string     `gorm:"size:100;not null" json:"reason"`
	Details    string     `gorm:"type:text;not null" json:"details"`
	Status     string     `gorm:"size:30;not null;default:'pending';index" json:"status"` // pending | reviewed | resolved | dismissed

	Event Event `gorm:"foreignKey:EventID" json:"-"`
	User  User  `gorm:"foreignKey:ReporterID" json:"-"`
}

func (r *EventReport) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	if r.Status == "" {
		r.Status = "pending"
	}
	return nil
}

type SupportTicket struct {
	BaseModel
	UserID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`
	Reference string     `gorm:"size:40;uniqueIndex;not null" json:"reference"`
	Category  string     `gorm:"size:50;not null;index" json:"category"` // ticketing | payment | refund | account | event | other
	Subject   string     `gorm:"size:255;not null" json:"subject"`
	Message   string     `gorm:"type:text;not null" json:"message"`
	OrderID   *uuid.UUID `gorm:"type:uuid;index" json:"order_id,omitempty"`
	EventID   *uuid.UUID `gorm:"type:uuid;index" json:"event_id,omitempty"`
	Status    string     `gorm:"size:30;not null;default:'open';index" json:"status"` // open | in_progress | resolved | closed

	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (s *SupportTicket) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	if s.Status == "" {
		s.Status = "open"
	}
	return nil
}
