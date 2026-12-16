package requests

type BankAccountCreateRequest struct {
	BankName      string `json:"bank_name" validate:"required,min=2,max=150"`
	BankCode      string `json:"bank_code" validate:"required,min=3,max=20"`
	AccountNumber string `json:"account_number" validate:"required,min=8,max=20,numeric"`
	AccountName   string `json:"account_name" validate:"required,min=2,max=200"`
	Currency      string `json:"currency" validate:"omitempty,len=3"`
	IsDefault     bool   `json:"is_default"`
}

type WalletPinSetRequest struct {
	CurrentPin string `json:"current_pin,omitempty" validate:"omitempty,len=4,numeric"`
	NewPin     string `json:"new_pin" validate:"required,len=4,numeric"`
	ConfirmPin string `json:"confirm_pin" validate:"required,eqfield=NewPin"`
}

type WithdrawRequest struct {
	BankAccountID string `json:"bank_account_id" validate:"required,uuid"`
	AmountMinor   int64  `json:"amount_minor" validate:"required,min=10000"` // minimum 100.00 in minor units
	Currency      string `json:"currency" validate:"omitempty,len=3"`
	Pin           string `json:"pin" validate:"required,len=4,numeric"`
	Note          string `json:"note" validate:"omitempty,max=255"`
}
