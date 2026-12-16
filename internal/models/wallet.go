package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type OrganizerBankAccount struct {
	BaseModel
	UserID        uuid.UUID `gorm:"type:uuid;not null;index" json:"user_id"`
	BankName      string    `gorm:"size:150;not null" json:"bank_name"`
	BankCode      string    `gorm:"size:20;not null" json:"bank_code"`
	AccountNumber string    `gorm:"size:30;not null" json:"account_number"`
	AccountName   string    `gorm:"size:200;not null" json:"account_name"`
	Currency      string    `gorm:"size:3;not null;default:'NGN'" json:"currency"`
	IsDefault     bool      `gorm:"default:false" json:"is_default"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (b *OrganizerBankAccount) BeforeCreate(tx *gorm.DB) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	if b.Currency == "" {
		b.Currency = "NGN"
	}
	return nil
}

type WalletPin struct {
	BaseModel
	UserID  uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"user_id"`
	PinHash string    `gorm:"size:255;not null" json:"-"`

	User User `gorm:"foreignKey:UserID" json:"-"`
}

func (p *WalletPin) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

type WithdrawalStatus string

const (
	WithdrawalStatusPending    WithdrawalStatus = "pending"
	WithdrawalStatusProcessing WithdrawalStatus = "processing"
	WithdrawalStatusCompleted  WithdrawalStatus = "completed"
	WithdrawalStatusFailed     WithdrawalStatus = "failed"
)

type WithdrawalRequest struct {
	BaseModel
	UserID            uuid.UUID        `gorm:"type:uuid;not null;index" json:"user_id"`
	BankAccountID     uuid.UUID        `gorm:"type:uuid;not null;index" json:"bank_account_id"`
	Reference         string           `gorm:"size:64;uniqueIndex;not null" json:"reference"`
	AmountMinor       int64            `gorm:"not null" json:"amount_minor"`
	FeeMinor          int64            `gorm:"not null;default:0" json:"fee_minor"`
	NetAmountMinor    int64            `gorm:"not null" json:"net_amount_minor"`
	Currency          string           `gorm:"size:3;not null;default:'NGN'" json:"currency"`
	BankName          string           `gorm:"size:150;not null" json:"bank_name"`
	AccountNumberMask string           `gorm:"size:20;not null" json:"account_number_mask"`
	AccountName       string           `gorm:"size:200;not null" json:"account_name"`
	Note              string           `gorm:"size:255" json:"note,omitempty"`
	Status            WithdrawalStatus `gorm:"size:30;not null;default:'completed';index" json:"status"`
	ProcessedAt       *time.Time       `json:"processed_at,omitempty"`
	FailureReason     string           `gorm:"size:500" json:"failure_reason,omitempty"`

	User        User                 `gorm:"foreignKey:UserID" json:"-"`
	BankAccount OrganizerBankAccount `gorm:"foreignKey:BankAccountID" json:"-"`
}

func (w *WithdrawalRequest) BeforeCreate(tx *gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	if w.Status == "" {
		w.Status = WithdrawalStatusCompleted
	}
	if w.Currency == "" {
		w.Currency = "NGN"
	}
	return nil
}
