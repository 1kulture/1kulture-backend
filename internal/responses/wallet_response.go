package responses

import (
	"time"

	"github.com/google/uuid"
)

type BankAccountResponse struct {
	ID                uuid.UUID `json:"id"`
	BankName          string    `json:"bank_name"`
	BankCode          string    `json:"bank_code"`
	AccountNumberMask string    `json:"account_number_mask"`
	AccountName       string    `json:"account_name"`
	Currency          string    `json:"currency"`
	IsDefault         bool      `json:"is_default"`
	CreatedAt         time.Time `json:"created_at"`
}

type WalletSummaryResponse struct {
	Currency         string                `json:"currency"`
	HeldMinor        int64                 `json:"held_minor"`
	AvailableMinor   int64                 `json:"available_minor"`
	PaidOutMinor     int64                 `json:"paid_out_minor"`
	HasPin           bool                  `json:"has_pin"`
	BankAccountCount int                   `json:"bank_account_count"`
	BankAccounts     []BankAccountResponse `json:"bank_accounts"`
}

type WithdrawalResponse struct {
	ID                uuid.UUID  `json:"id"`
	Reference         string     `json:"reference"`
	BankAccountID     uuid.UUID  `json:"bank_account_id"`
	AmountMinor       int64      `json:"amount_minor"`
	FeeMinor          int64      `json:"fee_minor"`
	NetAmountMinor    int64      `json:"net_amount_minor"`
	Currency          string     `json:"currency"`
	BankName          string     `json:"bank_name"`
	AccountNumberMask string     `json:"account_number_mask"`
	AccountName       string     `json:"account_name"`
	Note              string     `json:"note,omitempty"`
	Status            string     `json:"status"`
	ProcessedAt       *time.Time `json:"processed_at,omitempty"`
	FailureReason     string     `json:"failure_reason,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}
