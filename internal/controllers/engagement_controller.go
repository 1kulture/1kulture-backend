package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type EngagementController struct {
	service serviceInterfaces.EngagementService
}

func NewEngagementController(s serviceInterfaces.EngagementService) *EngagementController {
	return &EngagementController{service: s}
}

// HostDashboard godoc
// @Summary [Step 4] Host dashboard summary & recent orders
// @Description Screen: Host > Home Dashboard. Aggregates total/published/draft events, paid orders, tickets sold, gross/net revenue, escrow held, available balance, and top 5 recent orders. Next: load GET /events/me or POST /events.
// @Tags 06 · Host Onboarding & Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param currency query string false "Currency code" default(NGN)
// @Success 200 {object} responses.HostDashboardResponse "Dashboard metrics"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /host/dashboard [get]
func (c *EngagementController) HostDashboard(ctx *gin.Context) {
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	currency := ctx.DefaultQuery("currency", "NGN")
	res, err := c.service.GetHostDashboard(ctx.Request.Context(), actorID, currency)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Host dashboard retrieved", res)
}

// SubmitInquiry godoc
// @Summary [Step 6] Submit a special inquiry to event organizer
// @Description Screen: Event Details > Special Inquiries. Sends an inquiry (e.g. accessibility, VIP/group requests) directly to the organizer; name/email/phone default to signed-in profile.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.EventInquiryRequest true "Inquiry details"
// @Success 201 {object} responses.EventInquiryResponse "Inquiry submitted"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID or missing email"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/inquiries [post]
func (c *EngagementController) SubmitInquiry(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.EventInquiryRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.SubmitInquiry(ctx.Request.Context(), userID, eventID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Inquiry sent to organizer", res)
}

// ListInquiries godoc
// @Summary [Step 5] List special inquiries for an event
// @Description Screen: Host > Event Details > Inquiries. Lists attendee inquiries received for this event (organizer/co-organizer only).
// @Tags 09 · Host Orders & Guest List
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.EventInquiryResponse "Inquiries"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/inquiries [get]
func (c *EngagementController) ListInquiries(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListEventInquiries(ctx.Request.Context(), actorID, eventID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Event inquiries retrieved", list, page, perPage, total)
}

// ReportEvent godoc
// @Summary [Step 8] Report an event or ticket issue
// @Description Screen: Tickets > Ticket Details > Report Event. Files a formal report for fraud, cancellation without refund, misleading info, or safety concerns.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.EventReportRequest true "Report reason, optional ticket_id, and details"
// @Success 201 {object} responses.EventReportResponse "Report submitted"
// @Failure 400 {object} responses.ErrorResponse "Invalid event or ticket ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (ticket owned by another user)"
// @Failure 404 {object} responses.ErrorResponse "Event or ticket not found"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/report [post]
func (c *EngagementController) ReportEvent(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.EventReportRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.ReportEvent(ctx.Request.Context(), userID, eventID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Event report submitted", res)
}

// CreateSupportTicket godoc
// @Summary [Step 9] Create customer support ticket
// @Description Screen: Profile > Customer Support. Opens a customer support request with optional order_id or event_id reference.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.SupportTicketCreateRequest true "Support request details"
// @Success 201 {object} responses.SupportTicketResponse "Support ticket opened"
// @Failure 400 {object} responses.ErrorResponse "Invalid order/event reference"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /support/tickets [post]
func (c *EngagementController) CreateSupportTicket(ctx *gin.Context) {
	var req requests.SupportTicketCreateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.CreateSupportTicket(ctx.Request.Context(), userID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Support ticket created", res)
}

// ListMySupportTickets godoc
// @Summary [Step 10] List my customer support tickets
// @Description Screen: Profile > Customer Support > History. Lists all support tickets submitted by the signed-in user.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(20)
// @Success 200 {array} responses.SupportTicketResponse "Support tickets"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /support/tickets/me [get]
func (c *EngagementController) ListMySupportTickets(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListMySupportTickets(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Support tickets retrieved", list, page, perPage, total)
}

// GetSupportTicket godoc
// @Summary [Step 11] Get customer support ticket details
// @Description Screen: Profile > Customer Support > Ticket Thread. Returns status and details of a single support ticket owned by the signed-in user.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Support Ticket ID (UUID)"
// @Success 200 {object} responses.SupportTicketResponse "Support ticket details"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Support ticket not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /support/tickets/{id} [get]
func (c *EngagementController) GetSupportTicket(ctx *gin.Context) {
	ticketID, ok := parseUUIDParam(ctx, "id", "support ticket")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetSupportTicket(ctx.Request.Context(), userID, ticketID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Support ticket retrieved", res)
}
