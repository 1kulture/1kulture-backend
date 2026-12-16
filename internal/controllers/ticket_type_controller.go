package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type TicketTypeController struct {
	service serviceInterfaces.TicketTypeService
}

func NewTicketTypeController(s serviceInterfaces.TicketTypeService) *TicketTypeController {
	return &TicketTypeController{service: s}
}

// CreateTicketType godoc
// @Summary [Step 1] Create a ticket type tier (Free or Paid)
// @Description Screen: Host > Create Event > Ticket Tiers. Creates a free (price_minor=0) or paid ticket tier for an event. Next: repeat for additional tiers, create promo codes, or publish event via POST /events/{id}/publish.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.TicketTypeCreateRequest true "Ticket tier definition (set price_minor=0 for free tickets)"
// @Success 201 {object} responses.TicketTypeResponse "Created"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID or business rule error"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (organizer/co-organizer only)"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Field-level validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/ticket-types [post]
func (c *TicketTypeController) Create(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.TicketTypeCreateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Create(ctx.Request.Context(), actorID, eventID, &req)
	if err != nil {
		logger.WithRequest(ctx).Error("CreateTicketType: ", err)
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Ticket type created", res)
}

// ListTicketTypes godoc
// @Summary [Step 2] List ticket tiers for an event
// @Description Screen: Event Details / Checkout Sheet. Lists active visible ticket tiers with remaining stock and pricing (authenticated organizers/co-organizers also see hidden tiers). Next: optionally preview a promo via POST /promo-codes/validate, then call POST /orders.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Param id path string true "Event ID (UUID)"
// @Success 200 {array} responses.TicketTypeResponse "Ticket tiers"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/ticket-types [get]
func (c *TicketTypeController) List(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	list, err := c.service.List(ctx.Request.Context(), eventID, viewerIDFromCtx(ctx))
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket types retrieved", list)
}

// UpdateTicketType godoc
// @Summary [Step 2] Update a ticket type tier
// @Description Screen: Host > Edit Event > Ticket Tiers. Updates price, quantity (cannot go below sold + reserved), sale dates, or visibility.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param tt_id path string true "Ticket Type ID (UUID)"
// @Param request body requests.TicketTypeUpdateRequest true "Updated fields"
// @Success 200 {object} responses.TicketTypeResponse "Updated"
// @Failure 400 {object} responses.ErrorResponse "Invalid request or business rule violation"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event or ticket type not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/ticket-types/{tt_id} [put]
func (c *TicketTypeController) Update(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	ttID, ok := parseUUIDParam(ctx, "tt_id", "ticket type")
	if !ok {
		return
	}
	var req requests.TicketTypeUpdateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Update(ctx.Request.Context(), actorID, eventID, ttID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket type updated", res)
}

// DeleteTicketType godoc
// @Summary [Step 3] Delete a ticket type tier
// @Description Screen: Host > Edit Event > Ticket Tiers. Removes a tier that has zero sold tickets.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param tt_id path string true "Ticket Type ID (UUID)"
// @Success 200 {object} responses.Response "Deleted"
// @Failure 400 {object} responses.ErrorResponse "Cannot delete tier with sold tickets"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event or ticket type not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/ticket-types/{tt_id} [delete]
func (c *TicketTypeController) Delete(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	ttID, ok := parseUUIDParam(ctx, "tt_id", "ticket type")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), actorID, eventID, ttID); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket type deleted", nil)
}
