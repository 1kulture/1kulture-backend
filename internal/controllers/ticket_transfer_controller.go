package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"
	"github.com/1kulture/1kulture-backend/internal/utils/validator"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type TicketTransferController struct {
	service serviceInterfaces.TicketTransferService
}

func NewTicketTransferController(s serviceInterfaces.TicketTransferService) *TicketTransferController {
	return &TicketTransferController{service: s}
}

// InitiateTransfer godoc
// @Summary [Step 3] Initiate ticket transfer
// @Description Screen: Tickets > Ticket Info > Transfer Ticket. Sends a ticket to another recipient's email address with a claim token. Next: recipient views GET /ticket-transfers/token/{token} and calls POST /ticket-transfers/accept.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID (UUID)"
// @Param request body requests.InitiateTransferRequest true "Recipient details"
// @Success 201 {object} responses.TicketTransferResponse "Transfer initiated"
// @Failure 400 {object} responses.ErrorResponse "Ticket not transferable"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Ticket not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /tickets/{id}/transfer [post]
func (c *TicketTransferController) Initiate(ctx *gin.Context) {
	ticketID, ok := parseUUIDParam(ctx, "id", "ticket")
	if !ok {
		return
	}
	var req requests.InitiateTransferRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.InitiateTransfer(ctx.Request.Context(), actorID, ticketID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Transfer initiated", res)
}

// AcceptTransfer godoc
// @Summary [Step 4b] Accept incoming ticket transfer
// @Description Screen: Ticket Transfer Claim. Recipient accepts a transfer token and receives a newly issued ticket QR.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.AcceptTransferRequest true "Transfer token"
// @Success 200 {object} responses.TicketResponse "Accepted ticket"
// @Failure 400 {object} responses.ErrorResponse "Expired or invalid token"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Transfer not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/accept [post]
func (c *TicketTransferController) Accept(ctx *gin.Context) {
	var req requests.AcceptTransferRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.AcceptTransfer(ctx.Request.Context(), actorID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transfer accepted", res)
}

// DeclineTransfer godoc
// @Summary [Step 4c] Decline incoming ticket transfer
// @Description Screen: Ticket Transfer Claim. Recipient declines the transfer so the original ticket remains active for the sender.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.DeclineTransferRequest true "Transfer token"
// @Success 200 {object} responses.TicketTransferResponse "Declined"
// @Failure 400 {object} responses.ErrorResponse "Expired or invalid transfer"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/decline [post]
func (c *TicketTransferController) Decline(ctx *gin.Context) {
	var req requests.DeclineTransferRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.DeclineTransfer(ctx.Request.Context(), actorID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transfer declined", res)
}

// CancelTransfer godoc
// @Summary [Step 5] Cancel pending ticket transfer
// @Description Screen: Tickets > Sent Transfers. Sender cancels an unaccepted transfer.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transfer ID (UUID)"
// @Success 200 {object} responses.TicketTransferResponse "Cancelled"
// @Failure 400 {object} responses.ErrorResponse "Transfer is not pending"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Transfer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/{id}/cancel [post]
func (c *TicketTransferController) Cancel(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "transfer")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.CancelTransfer(ctx.Request.Context(), actorID, id)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transfer cancelled", res)
}

// GetTransferByToken godoc
// @Summary [Step 4a] Preview ticket transfer by token (Public)
// @Description Screen: Shared Transfer Claim Link. Public preview so recipient sees event/sender details before signing in and calling POST /ticket-transfers/accept or decline.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Param token path string true "Transfer claim token"
// @Success 200 {object} responses.TicketTransferResponse "Transfer preview"
// @Failure 400 {object} responses.ErrorResponse "Invalid token"
// @Failure 404 {object} responses.ErrorResponse "Transfer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/token/{token} [get]
func (c *TicketTransferController) GetByToken(ctx *gin.Context) {
	token := strings.TrimSpace(ctx.Param("token"))
	if token == "" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "token",
			Message: "Transfer token is required",
			Tag:     "required",
		}})
		return
	}
	res, err := c.service.GetTransferByToken(ctx.Request.Context(), token)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transfer retrieved", res)
}

// GetTransfer godoc
// @Summary [Step 5b] Get ticket transfer by ID
// @Description Screen: Tickets > Transfers. Retrieves details of a sent or received ticket transfer.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Transfer ID (UUID)"
// @Success 200 {object} responses.TicketTransferResponse "Transfer details"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Transfer not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/{id} [get]
func (c *TicketTransferController) Get(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "transfer")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetTransfer(ctx.Request.Context(), viewerID, id)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Transfer retrieved", res)
}

// ListMyTransfers godoc
// @Summary [Step 5c] List my ticket transfers
// @Description Screen: Tickets > Transfers. Paginated list of transfers initiated by or sent to the authenticated user.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.TicketTransferResponse "Transfers"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /ticket-transfers/me [get]
func (c *TicketTransferController) ListMine(ctx *gin.Context) {
	page, perPage := parsePagination(ctx, 20)
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.ListMyTransfers(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Transfers retrieved", list, page, perPage, total)
}
