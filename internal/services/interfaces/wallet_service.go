package interfaces

import (
	"context"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	"github.com/google/uuid"
)

type WalletService interface {
	GetSummary(ctx context.Context, userID uuid.UUID, currency string) (*responses.WalletSummaryResponse, error)
	AddBankAccount(ctx context.Context, userID uuid.UUID, req *requests.BankAccountCreateRequest) (*responses.BankAccountResponse, error)
	ListBankAccounts(ctx context.Context, userID uuid.UUID) ([]responses.BankAccountResponse, error)
	DeleteBankAccount(ctx context.Context, userID, accountID uuid.UUID) error
	SetPin(ctx context.Context, userID uuid.UUID, req *requests.WalletPinSetRequest) error
	Withdraw(ctx context.Context, userID uuid.UUID, req *requests.WithdrawRequest) (*responses.WithdrawalResponse, error)
	ListWithdrawals(ctx context.Context, userID uuid.UUID, page, perPage int) ([]responses.WithdrawalResponse, int64, error)
	GetWithdrawal(ctx context.Context, userID, withdrawalID uuid.UUID) (*responses.WithdrawalResponse, error)
}
