package controllers

import (
	"github.com/gin-gonic/gin"

	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type LedgerController struct {
	service serviceInterfaces.LedgerService
}

func NewLedgerController(s serviceInterfaces.LedgerService) *LedgerController {
	return &LedgerController{service: s}
}

// MyBalance godoc
// @Summary [Step 2] Get host escrow & available ledger balance
// @Description Screen: Host > Wallet. Shows funds currently held in escrow, released/available for payout, and total paid out.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param currency query string false "ISO-4217 currency code" default(NGN)
// @Success 200 {object} responses.BalanceResponse "Balance"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ledger/balance [get]
func (c *LedgerController) MyBalance(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	currency := ctx.DefaultQuery("currency", "NGN")
	res, err := c.service.GetBalance(ctx.Request.Context(), userID, currency)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Balance retrieved", res)
}

// ListMine godoc
// @Summary [Step 3] List my immutable ledger entries
// @Description Screen: Host > Wallet > Transaction History. Lists credit/debit ledger entries across ticket sales, escrow releases, refunds, and payouts.
// @Tags 11 · Host Wallet & Payouts
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.LedgerEntryResponse "Ledger entries"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ledger/entries [get]
func (c *LedgerController) ListMine(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListEntries(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Ledger entries retrieved", list, page, perPage, total)
}

// OrganizerBalance godoc
// @Summary Get an organizer's balance (Admin)
// @Description Admin only. Inspects escrow held, available, and paid-out balances for an organizer.
// @Tags 14 · Admin Configuration
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param organizer_id path string true "Organizer ID (UUID)"
// @Param currency query string false "Currency code" default(NGN)
// @Success 200 {object} responses.BalanceResponse "Balance"
// @Failure 400 {object} responses.ErrorResponse "Invalid organizer ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (admin only)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /admin/ledger/{organizer_id}/balance [get]
func (c *LedgerController) OrganizerBalance(ctx *gin.Context) {
	orgID, ok := parseUUIDParam(ctx, "organizer_id", "organizer")
	if !ok {
		return
	}
	currency := ctx.DefaultQuery("currency", "NGN")
	res, err := c.service.GetBalance(ctx.Request.Context(), orgID, currency)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Balance retrieved", res)
}
