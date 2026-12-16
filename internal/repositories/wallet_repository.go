package repositories

import (
	"context"
	"fmt"

	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type bankAccountRepository struct{ db *gorm.DB }

func NewBankAccountRepository(db *gorm.DB) interfaces.BankAccountRepository {
	return &bankAccountRepository{db: db}
}

func (r *bankAccountRepository) Create(ctx context.Context, acc *models.OrganizerBankAccount) error {
	if err := r.db.WithContext(ctx).Create(acc).Error; err != nil {
		return fmt.Errorf("failed to create bank account: %w", err)
	}
	return nil
}

func (r *bankAccountRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.OrganizerBankAccount, error) {
	var acc models.OrganizerBankAccount
	if err := r.db.WithContext(ctx).First(&acc, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find bank account: %w", err)
	}
	return &acc, nil
}

func (r *bankAccountRepository) FindByUser(ctx context.Context, userID uuid.UUID) ([]models.OrganizerBankAccount, error) {
	var list []models.OrganizerBankAccount
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("is_default desc, created_at desc").
		Find(&list).Error; err != nil {
		return nil, fmt.Errorf("failed to list bank accounts: %w", err)
	}
	return list, nil
}

func (r *bankAccountRepository) ClearDefaultForUser(ctx context.Context, userID uuid.UUID) error {
	if err := r.db.WithContext(ctx).
		Model(&models.OrganizerBankAccount{}).
		Where("user_id = ? AND is_default = true", userID).
		Update("is_default", false).Error; err != nil {
		return fmt.Errorf("failed to clear default bank account: %w", err)
	}
	return nil
}

func (r *bankAccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.db.WithContext(ctx).Delete(&models.OrganizerBankAccount{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete bank account: %w", err)
	}
	return nil
}

type walletPinRepository struct{ db *gorm.DB }

func NewWalletPinRepository(db *gorm.DB) interfaces.WalletPinRepository {
	return &walletPinRepository{db: db}
}

func (r *walletPinRepository) FindByUser(ctx context.Context, userID uuid.UUID) (*models.WalletPin, error) {
	var pin models.WalletPin
	if err := r.db.WithContext(ctx).First(&pin, "user_id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find wallet PIN: %w", err)
	}
	return &pin, nil
}

func (r *walletPinRepository) Upsert(ctx context.Context, pin *models.WalletPin) error {
	if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"pin_hash", "updated_at"}),
	}).Create(pin).Error; err != nil {
		return fmt.Errorf("failed to save wallet PIN: %w", err)
	}
	return nil
}

type withdrawalRepository struct{ db *gorm.DB }

func NewWithdrawalRepository(db *gorm.DB) interfaces.WithdrawalRepository {
	return &withdrawalRepository{db: db}
}

func (r *withdrawalRepository) Create(ctx context.Context, req *models.WithdrawalRequest) error {
	if err := r.db.WithContext(ctx).Create(req).Error; err != nil {
		return fmt.Errorf("failed to create withdrawal request: %w", err)
	}
	return nil
}

func (r *withdrawalRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.WithdrawalRequest, error) {
	var req models.WithdrawalRequest
	if err := r.db.WithContext(ctx).First(&req, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to find withdrawal request: %w", err)
	}
	return &req, nil
}

func (r *withdrawalRepository) FindByUser(ctx context.Context, userID uuid.UUID, page, perPage int) ([]models.WithdrawalRequest, int64, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	var list []models.WithdrawalRequest
	var total int64
	q := r.db.WithContext(ctx).Model(&models.WithdrawalRequest{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count withdrawals: %w", err)
	}
	offset := (page - 1) * perPage
	if err := q.Order("created_at desc").Limit(perPage).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list withdrawals: %w", err)
	}
	return list, total, nil
}
