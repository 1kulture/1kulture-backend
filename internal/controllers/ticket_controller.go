package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"

	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"
	"github.com/1kulture/1kulture-backend/internal/utils/validator"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type TicketController struct {
	service serviceInterfaces.TicketService
}

func NewTicketController(s serviceInterfaces.TicketService) *TicketController {
	return &TicketController{service: s}
}

// GetTicket godoc
// @Summary [Step 2] Get ticket details & QR payload
// @Description Screen: Tickets > Ticket Info / QR Pass (Physical or Online meeting link). Returns QR payload, ticket tier name, price, and full event summary. Next: transfer via POST /tickets/{id}/transfer or request refund via POST /orders/{id}/refunds.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Ticket ID (UUID)"
// @Success 200 {object} responses.TicketWithQRResponse "Ticket details with QR payload"
// @Failure 400 {object} responses.ErrorResponse "Invalid ticket ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Ticket not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /tickets/{id} [get]
func (c *TicketController) Get(ctx *gin.Context) {
	tid, ok := parseUUIDParam(ctx, "id", "ticket")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetTicket(ctx.Request.Context(), viewerID, tid)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket retrieved", res)
}

// GetTicketByCode godoc
// @Summary [Step 2b] Lookup ticket by code
// @Description Screen: Tickets / Gate Support. Looks up ticket details and QR payload using its TKT_ code (ticket owner or event staff/organizer only).
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param code path string true "Ticket code"
// @Success 200 {object} responses.TicketWithQRResponse "Ticket"
// @Failure 400 {object} responses.ErrorResponse "Invalid code"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /tickets/code/{code} [get]
func (c *TicketController) GetByCode(ctx *gin.Context) {
	code := strings.TrimSpace(ctx.Param("code"))
	if code == "" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "code",
			Message: "Ticket code is required",
			Tag:     "required",
		}})
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetTicketByCode(ctx.Request.Context(), viewerID, code)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket retrieved", res)
}

// ListMyTickets godoc
// @Summary [Step 1] List my tickets (Upcoming / Past)
// @Description Screen: Tickets > Upcoming / Past. Lists tickets owned by the signed-in user with embedded event location/virtual URL and tier info. Filter with timeframe=upcoming or timeframe=past. Next: open GET /tickets/{id} for QR pass.
// @Tags 05 · My Tickets & Support
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param timeframe query string false "upcoming | past"
// @Param status query string false "valid | used | cancelled | refunded | transferred"
// @Param search query string false "Filter by ticket code or holder name/email"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Per page" default(20)
// @Success 200 {array} responses.TicketResponse "Tickets"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Invalid filter value"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /tickets/me [get]
func (c *TicketController) ListMine(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	filter, valid := parseTicketFilter(ctx, true)
	if !valid {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListMyTickets(ctx.Request.Context(), userID, filter, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Tickets retrieved", list, page, perPage, total)
}

// ListEventTickets godoc
// @Summary [Step 2] Guest List — list & search sold tickets for an event
// @Description Screen: Host > Guest List. Organizer/co-organizer views attendee tickets filterable by status or search query. Next: check attendees in via POST /events/{id}/checkin/scan or manual.
// @Tags 09 · Host Orders & Guest List
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param status query string false "valid | used | cancelled | refunded | transferred"
// @Param search query string false "Filter by ticket code or holder name/email"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Per page" default(20)
// @Success 200 {array} responses.TicketResponse "Tickets"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Invalid filter value"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/tickets [get]
func (c *TicketController) ListEventTickets(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	filter, valid := parseTicketFilter(ctx, false)
	if !valid {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.service.ListEventTickets(ctx.Request.Context(), actorID, eventID, filter, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Tickets retrieved", list, page, perPage, total)
}

func parseTicketFilter(ctx *gin.Context, allowTimeframe bool) (repoInterfaces.TicketFilter, bool) {
	status := strings.ToLower(strings.TrimSpace(ctx.Query("status")))
	if status != "" && status != "valid" && status != "used" && status != "cancelled" && status != "refunded" && status != "transferred" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "status",
			Message: "status must be one of: valid, used, cancelled, refunded, transferred",
			Tag:     "oneof",
			Value:   status,
		}})
		return repoInterfaces.TicketFilter{}, false
	}
	timeframe := strings.ToLower(strings.TrimSpace(ctx.Query("timeframe")))
	if timeframe != "" {
		if !allowTimeframe || (timeframe != "upcoming" && timeframe != "past") {
			response.ValidationError(ctx, validator.ValidationErrors{{
				Field:   "timeframe",
				Message: "timeframe must be one of: upcoming, past",
				Tag:     "oneof",
				Value:   timeframe,
			}})
			return repoInterfaces.TicketFilter{}, false
		}
	}
	return repoInterfaces.TicketFilter{
		Status:    status,
		Timeframe: timeframe,
		Search:    strings.TrimSpace(ctx.Query("search")),
	}, true
}
