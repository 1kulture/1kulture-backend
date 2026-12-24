package services

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/1kulture/1kulture-backend/internal/models"
	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/responses"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/idgen"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

type walletService struct {
	bankRepo       repoInterfaces.BankAccountRepository
	pinRepo        repoInterfaces.WalletPinRepository
	withdrawalRepo repoInterfaces.WithdrawalRepository
	ledgerSvc      serviceInterfaces.LedgerService
	auditLogRepo   repoInterfaces.AuditLogRepository
	userLocks      sync.Map
}

func (s *walletService) lockUser(userID uuid.UUID) func() {
	muVal, _ := s.userLocks.LoadOrStore(userID, &sync.Mutex{})
	mu := muVal.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func NewWalletService(
	bankRepo repoInterfaces.BankAccountRepository,
	pinRepo repoInterfaces.WalletPinRepository,
	withdrawalRepo repoInterfaces.WithdrawalRepository,
	ledgerSvc serviceInterfaces.LedgerService,
	auditLogRepo repoInterfaces.AuditLogRepository,
) serviceInterfaces.WalletService {
	return &walletService{
		bankRepo:       bankRepo,
		pinRepo:        pinRepo,
		withdrawalRepo: withdrawalRepo,
		ledgerSvc:      ledgerSvc,
		auditLogRepo:   auditLogRepo,
	}
}

func (s *walletService) GetSummary(ctx context.Context, userID uuid.UUID, currency string) (*responses.WalletSummaryResponse, error) {
	if currency == "" {
		currency = "NGN"
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))

	bal, err := s.ledgerSvc.GetBalance(ctx, userID, currency)
	if err != nil {
		return nil, err
	}
	accounts, err := s.bankRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	pin, err := s.pinRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	accountDTOs := make([]responses.BankAccountResponse, 0, len(accounts))
	for i := range accounts {
		accountDTOs = append(accountDTOs, *toBankAccountResponse(&accounts[i]))
	}

	return &responses.WalletSummaryResponse{
		Currency:         currency,
		HeldMinor:        bal.HeldMinor,
		AvailableMinor:   bal.AvailableMinor,
		PaidOutMinor:     bal.PaidOutMinor,
		HasPin:           pin != nil,
		BankAccountCount: len(accountDTOs),
		BankAccounts:     accountDTOs,
	}, nil
}

func (s *walletService) AddBankAccount(ctx context.Context, userID uuid.UUID, req *requests.BankAccountCreateRequest) (*responses.BankAccountResponse, error) {
	existing, err := s.bankRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	accNum := strings.TrimSpace(req.AccountNumber)
	for _, e := range existing {
		if e.AccountNumber == accNum && e.BankCode == strings.TrimSpace(req.BankCode) {
			return nil, fmt.Errorf("this bank account is already saved on your profile")
		}
	}

	isDefault := req.IsDefault || len(existing) == 0
	if isDefault {
		if err := s.bankRepo.ClearDefaultForUser(ctx, userID); err != nil {
			return nil, err
		}
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "NGN"
	}

	acc := &models.OrganizerBankAccount{
		UserID:        userID,
		BankName:      strings.TrimSpace(req.BankName),
		BankCode:      strings.TrimSpace(req.BankCode),
		AccountNumber: accNum,
		AccountName:   strings.TrimSpace(req.AccountName),
		Currency:      currency,
		IsDefault:     isDefault,
	}
	if err := s.bankRepo.Create(ctx, acc); err != nil {
		return nil, err
	}
	s.audit(ctx, &userID, "BANK_ACCOUNT_ADDED", "bank_account", acc.ID.String())
	return toBankAccountResponse(acc), nil
}

func (s *walletService) ListBankAccounts(ctx context.Context, userID uuid.UUID) ([]responses.BankAccountResponse, error) {
	list, err := s.bankRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]responses.BankAccountResponse, 0, len(list))
	for i := range list {
		out = append(out, *toBankAccountResponse(&list[i]))
	}
	return out, nil
}

func (s *walletService) DeleteBankAccount(ctx context.Context, userID, accountID uuid.UUID) error {
	acc, err := s.bankRepo.FindByID(ctx, accountID)
	if err != nil {
		return err
	}
	if acc == nil {
		return fmt.Errorf("bank account not found")
	}
	if acc.UserID != userID {
		return fmt.Errorf("forbidden")
	}
	if err := s.bankRepo.Delete(ctx, accountID); err != nil {
		return err
	}
	s.audit(ctx, &userID, "BANK_ACCOUNT_REMOVED", "bank_account", accountID.String())
	return nil
}

func (s *walletService) SetPin(ctx context.Context, userID uuid.UUID, req *requests.WalletPinSetRequest) error {
	existing, err := s.pinRepo.FindByUser(ctx, userID)
	if err != nil {
		return err
	}
	if existing != nil {
		if strings.TrimSpace(req.CurrentPin) == "" {
			return fmt.Errorf("current_pin is required when updating an existing transaction PIN")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(existing.PinHash), []byte(req.CurrentPin)); err != nil {
			return fmt.Errorf("current transaction PIN is incorrect")
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPin), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to secure PIN: %w", err)
	}
	pin := &models.WalletPin{
		UserID:  userID,
		PinHash: string(hash),
	}
	if err := s.pinRepo.Upsert(ctx, pin); err != nil {
		return err
	}
	s.audit(ctx, &userID, "WALLET_PIN_UPDATED", "wallet_pin", userID.String())
	return nil
}

func (s *walletService) Withdraw(ctx context.Context, userID uuid.UUID, req *requests.WithdrawRequest) (*responses.WithdrawalResponse, error) {
	unlock := s.lockUser(userID)
	defer unlock()

	pin, err := s.pinRepo.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if pin == nil {
		return nil, fmt.Errorf("transaction PIN is not set; please set a 4-digit PIN before withdrawing")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(pin.PinHash), []byte(req.Pin)); err != nil {
		return nil, fmt.Errorf("incorrect transaction PIN")
	}

	bankID, err := uuid.Parse(req.BankAccountID)
	if err != nil {
		return nil, fmt.Errorf("invalid bank_account_id")
	}
	bank, err := s.bankRepo.FindByID(ctx, bankID)
	if err != nil {
		return nil, err
	}
	if bank == nil {
		return nil, fmt.Errorf("bank account not found")
	}
	if bank.UserID != userID {
		return nil, fmt.Errorf("forbidden")
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = bank.Currency
	}
	if currency == "" {
		currency = "NGN"
	}

	bal, err := s.ledgerSvc.GetBalance(ctx, userID, currency)
	if err != nil {
		return nil, err
	}
	if bal.AvailableMinor < req.AmountMinor {
		return nil, fmt.Errorf("insufficient available balance (available: %d, requested: %d %s)", bal.AvailableMinor, req.AmountMinor, currency)
	}

	ref := idgen.WithdrawalReference()
	if err := s.ledgerSvc.RecordPayout(ctx, userID, req.AmountMinor, currency, ref); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	wr := &models.WithdrawalRequest{
		UserID:            userID,
		BankAccountID:     bank.ID,
		Reference:         ref,
		AmountMinor:       req.AmountMinor,
		FeeMinor:          0,
		NetAmountMinor:    req.AmountMinor,
		Currency:          currency,
		BankName:          bank.BankName,
		AccountNumberMask: maskAccountNumber(bank.AccountNumber),
		AccountName:       bank.AccountName,
		Note:              strings.TrimSpace(req.Note),
		Status:            models.WithdrawalStatusCompleted,
		ProcessedAt:       &now,
	}
	if err := s.withdrawalRepo.Create(ctx, wr); err != nil {
		return nil, err
	}
	s.audit(ctx, &userID, "WALLET_WITHDRAWAL", "withdrawal", wr.ID.String())
	return toWithdrawalResponse(wr), nil
}

func (s *walletService) ListWithdrawals(ctx context.Context, userID uuid.UUID, page, perPage int) ([]responses.WithdrawalResponse, int64, error) {
	list, total, err := s.withdrawalRepo.FindByUser(ctx, userID, page, perPage)
	if err != nil {
		return nil, 0, err
	}
	out := make([]responses.WithdrawalResponse, 0, len(list))
	for i := range list {
		out = append(out, *toWithdrawalResponse(&list[i]))
	}
	return out, total, nil
}

func (s *walletService) GetWithdrawal(ctx context.Context, userID, withdrawalID uuid.UUID) (*responses.WithdrawalResponse, error) {
	w, err := s.withdrawalRepo.FindByID(ctx, withdrawalID)
	if err != nil {
		return nil, err
	}
	if w == nil {
		return nil, fmt.Errorf("withdrawal not found")
	}
	if w.UserID != userID {
		return nil, fmt.Errorf("forbidden")
	}
	return toWithdrawalResponse(w), nil
}

func (s *walletService) audit(ctx context.Context, actorID *uuid.UUID, action, resource, resourceID string) {
	if s.auditLogRepo == nil {
		return
	}
	log := &models.AuditLog{
		UserID:     actorID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		IPAddress:  getContextString(ctx, "ip_address"),
		UserAgent:  getContextString(ctx, "user_agent"),
		Status:     "success",
	}
	if err := s.auditLogRepo.Create(ctx, log); err != nil {
		logger.Error("Failed to write audit log: ", err)
	}
}

func maskAccountNumber(num string) string {
	num = strings.TrimSpace(num)
	if len(num) <= 4 {
		return num
	}
	return strings.Repeat("*", len(num)-4) + num[len(num)-4:]
}

func toBankAccountResponse(b *models.OrganizerBankAccount) *responses.BankAccountResponse {
	return &responses.BankAccountResponse{
		ID:                b.ID,
		BankName:          b.BankName,
		BankCode:          b.BankCode,
		AccountNumberMask: maskAccountNumber(b.AccountNumber),
		AccountName:       b.AccountName,
		Currency:          b.Currency,
		IsDefault:         b.IsDefault,
		CreatedAt:         b.CreatedAt,
	}
}

func toWithdrawalResponse(w *models.WithdrawalRequest) *responses.WithdrawalResponse {
	return &responses.WithdrawalResponse{
		ID:                w.ID,
		Reference:         w.Reference,
		BankAccountID:     w.BankAccountID,
		AmountMinor:       w.AmountMinor,
		FeeMinor:          w.FeeMinor,
		NetAmountMinor:    w.NetAmountMinor,
		Currency:          w.Currency,
		BankName:          w.BankName,
		AccountNumberMask: w.AccountNumberMask,
		AccountName:       w.AccountName,
		Note:              w.Note,
		Status:            string(w.Status),
		ProcessedAt:       w.ProcessedAt,
		FailureReason:     w.FailureReason,
		CreatedAt:         w.CreatedAt,
	}
}
