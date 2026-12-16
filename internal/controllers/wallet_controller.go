package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type WalletController struct {
	service serviceInterfaces.WalletService
}

func NewWalletController(s serviceInterfaces.WalletService) *WalletController {
	return &WalletController{service: s}
}

// GetSummary godoc
// @Summary [Step 1] Wallet summary (balance, PIN flag & payout accounts)
// @Description Screen: Host > Wallet Overview. Returns escrow held, available payout balance, paid-out total, whether a 4-digit PIN is set, and saved bank accounts. Next: add a bank via POST /wallet/bank-accounts, set PIN via POST /wallet/pin, then withdraw via POST /wallet/withdraw.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param currency query string false "Currency code" default(NGN)
// @Success 200 {object} responses.WalletSummaryResponse "Wallet summary"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet [get]
func (c *WalletController) GetSummary(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	currency := ctx.DefaultQuery("currency", "NGN")
	res, err := c.service.GetSummary(ctx.Request.Context(), userID, currency)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Wallet summary retrieved", res)
}

// AddBankAccount godoc
// @Summary [Step 4] Add payout bank account
// @Description Screen: Host > Profile > Bank Details > Add Bank. Saves a payout destination bank account (first account defaults automatically).
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.BankAccountCreateRequest true "Bank account details"
// @Success 201 {object} responses.BankAccountResponse "Bank account saved"
// @Failure 400 {object} responses.ErrorResponse "Duplicate bank account or invalid input"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/bank-accounts [post]
func (c *WalletController) AddBankAccount(ctx *gin.Context) {
	var req requests.BankAccountCreateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.AddBankAccount(ctx.Request.Context(), userID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Bank account added", res)
}

// ListBankAccounts godoc
// @Summary [Step 5] List saved payout bank accounts
// @Description Screen: Host > Wallet > Withdraw / Bank Details. Lists the host's saved payout bank accounts (masked numbers).
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} responses.BankAccountResponse "Bank accounts"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/bank-accounts [get]
func (c *WalletController) ListBankAccounts(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, err := c.service.ListBankAccounts(ctx.Request.Context(), userID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Bank accounts retrieved", list)
}

// DeleteBankAccount godoc
// @Summary [Step 6] Remove saved payout bank account
// @Description Screen: Host > Profile > Bank Details > Remove Bank. Deletes a bank account owned by the authenticated host.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Bank Account ID (UUID)"
// @Success 200 {object} responses.Response "Removed"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Bank account not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/bank-accounts/{id} [delete]
func (c *WalletController) DeleteBankAccount(ctx *gin.Context) {
	accountID, ok := parseUUIDParam(ctx, "id", "bank account")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.DeleteBankAccount(ctx.Request.Context(), userID, accountID); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Bank account removed", nil)
}

// SetPin godoc
// @Summary [Step 7] Set or change 4-digit transaction PIN
// @Description Screen: Host > Profile > Change PIN. Sets initial 4-digit withdrawal PIN (omit current_pin when setting first time; supply current_pin when updating). Next: request payout via POST /wallet/withdraw.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.WalletPinSetRequest true "4-digit PIN payload"
// @Success 200 {object} responses.Response "Transaction PIN saved"
// @Failure 400 {object} responses.ErrorResponse "Incorrect current PIN or missing current_pin"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "PIN validation error (4 numeric digits, confirm_pin must match)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/pin [post]
func (c *WalletController) SetPin(ctx *gin.Context) {
	var req requests.WalletPinSetRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.SetPin(ctx.Request.Context(), userID, &req); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transaction PIN saved", nil)
}

// Withdraw godoc
// @Summary [Step 8] Request wallet payout / withdrawal
// @Description Screen: Host > Wallet > Withdraw -> Confirmation. Verifies 4-digit transaction PIN and available ledger balance, records immutable debit in ledger, and creates a payout confirmation record. Next: display confirmation or fetch GET /wallet/withdrawals/{id}.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.WithdrawRequest true "Withdrawal amount (>= 10000 minor), bank account ID, and 4-digit PIN"
// @Success 201 {object} responses.WithdrawalResponse "Withdrawal initiated & confirmation receipt"
// @Failure 400 {object} responses.ErrorResponse "Incorrect PIN, missing PIN, or insufficient available balance"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (bank account not owned by user)"
// @Failure 404 {object} responses.ErrorResponse "Bank account not found"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/withdraw [post]
func (c *WalletController) Withdraw(ctx *gin.Context) {
	var req requests.WithdrawRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Withdraw(ctx.Request.Context(), userID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Withdrawal initiated", res)
}

// ListWithdrawals godoc
// @Summary [Step 9] List withdrawal history
// @Description Screen: Host > Wallet > Withdrawals. Returns paginated payout requests.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.WithdrawalResponse "Withdrawals"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/withdrawals [get]
func (c *WalletController) ListWithdrawals(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListWithdrawals(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Withdrawals retrieved", list, page, perPage, total)
}

// GetWithdrawal godoc
// @Summary [Step 10] Get withdrawal confirmation receipt
// @Description Screen: Host > Wallet > Withdraw > Confirmation. Fetches single payout receipt details.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Withdrawal ID (UUID)"
// @Success 200 {object} responses.WithdrawalResponse "Withdrawal receipt"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Withdrawal not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /wallet/withdrawals/{id} [get]
func (c *WalletController) GetWithdrawal(ctx *gin.Context) {
	withdrawalID, ok := parseUUIDParam(ctx, "id", "withdrawal")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetWithdrawal(ctx.Request.Context(), userID, withdrawalID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Withdrawal details retrieved", res)
}
