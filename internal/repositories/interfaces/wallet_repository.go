package interfaces

import (
	"context"

	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/google/uuid"
)

type BankAccountRepository interface {
	Create(ctx context.Context, acc *models.OrganizerBankAccount) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.OrganizerBankAccount, error)
	FindByUser(ctx context.Context, userID uuid.UUID) ([]models.OrganizerBankAccount, error)
	ClearDefaultForUser(ctx context.Context, userID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type WalletPinRepository interface {
	FindByUser(ctx context.Context, userID uuid.UUID) (*models.WalletPin, error)
	Upsert(ctx context.Context, pin *models.WalletPin) error
}

type WithdrawalRepository interface {
	Create(ctx context.Context, req *models.WithdrawalRequest) error
	FindByID(ctx context.Context, id uuid.UUID) (*models.WithdrawalRequest, error)
	FindByUser(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.WithdrawalRequest, int64, error)
}
