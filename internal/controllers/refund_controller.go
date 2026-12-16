package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type RefundController struct {
	service serviceInterfaces.RefundService
}

func NewRefundController(s serviceInterfaces.RefundService) *RefundController {
	return &RefundController{service: s}
}

// RequestRefund godoc
// @Summary [Step 6] Request a ticket refund
// @Description Screen: Order Details > Cancel & Refund. Buyer requests a refund for specific tickets in a paid order according to the event refund policy window.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Param request body requests.RefundRequestPayload true "Ticket IDs to refund and reason"
// @Success 201 {object} responses.RefundResponse "Refund request created"
// @Failure 400 {object} responses.ErrorResponse "Outside refund window or invalid ticket status"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id}/refunds [post]
func (c *RefundController) Request(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	var req requests.RefundRequestPayload
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.RequestRefund(ctx.Request.Context(), actorID, orderID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Refund requested", res)
}

// DecideRefund godoc
// @Summary [Step 3] Approve or reject a refund request
// @Description Screen: Host > Refunds / Orders. Organizer/co-organizer approves or rejects a pending refund request (automatically refunds via payment provider and debits escrow/balance on approval).
// @Tags 09 · Host Orders & Guest List
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Refund ID (UUID)"
// @Param request body requests.RefundDecisionRequest true "Decision (approved | rejected) & optional note"
// @Success 200 {object} responses.RefundResponse "Refund reviewed"
// @Failure 400 {object} responses.ErrorResponse "Already decided or provider failure"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Refund not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /refunds/{id}/decide [post]
func (c *RefundController) Decide(ctx *gin.Context) {
	refundID, ok := parseUUIDParam(ctx, "id", "refund")
	if !ok {
		return
	}
	var req requests.RefundDecisionRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.DecideRefund(ctx.Request.Context(), actorID, refundID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Refund reviewed", res)
}

// GetRefund godoc
// @Summary [Step 7b] Get refund status details
// @Description Screen: Order Details > Refund Status. View refund status and review note (buyer or event organizer).
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Refund ID (UUID)"
// @Success 200 {object} responses.RefundResponse "Refund details"
// @Failure 400 {object} responses.ErrorResponse "Invalid refund ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Refund not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /refunds/{id} [get]
func (c *RefundController) Get(ctx *gin.Context) {
	refundID, ok := parseUUIDParam(ctx, "id", "refund")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetRefund(ctx.Request.Context(), viewerID, refundID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Refund retrieved", res)
}

// ListOrderRefunds godoc
// @Summary [Step 7] List refund requests for an order
// @Description Screen: Order Details. Lists all refund requests submitted for an order.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Order ID (UUID)"
// @Success 200 {array} responses.RefundResponse "Refunds"
// @Failure 400 {object} responses.ErrorResponse "Invalid order ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Order not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /orders/{id}/refunds [get]
func (c *RefundController) ListByOrder(ctx *gin.Context) {
	orderID, ok := parseUUIDParam(ctx, "id", "order")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.ListByOrder(ctx.Request.Context(), viewerID, orderID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Refunds retrieved", res)
}

// ListRefundsAdmin godoc
// @Summary List refunds by status (Admin)
// @Description Admin oversight view of platform refund requests filtered by status.
// @Tags 14 · Admin Configuration
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "pending | approved | rejected | processed"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.RefundResponse "Refunds"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (admin only)"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /admin/refunds [get]
func (c *RefundController) ListAdmin(ctx *gin.Context) {
	status := ctx.Query("status")
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListByStatus(ctx.Request.Context(), status, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Refunds retrieved", list, page, perPage, total)
}
