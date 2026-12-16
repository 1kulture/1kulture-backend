package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type PromoCodeController struct {
	service serviceInterfaces.PromoCodeService
}

func NewPromoCodeController(s serviceInterfaces.PromoCodeService) *PromoCodeController {
	return &PromoCodeController{service: s}
}

// CreatePromoCode godoc
// @Summary [Step 4] Create a promo code for an event
// @Description Screen: Host > Event Promotions. Creates a percentage (value_minor in bps, max 10000 = 100%) or fixed discount code optionally scoped to specific ticket_type_ids.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.PromoCodeCreateRequest true "Promo code settings"
// @Success 201 {object} responses.PromoCodeResponse "Created"
// @Failure 400 {object} responses.ErrorResponse "Invalid promo configuration"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 409 {object} responses.ErrorResponse "Promo code already exists"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/promo-codes [post]
func (c *PromoCodeController) Create(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.PromoCodeCreateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Create(ctx.Request.Context(), actorID, eventID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Promo code created", res)
}

// ListPromoCodes godoc
// @Summary [Step 5] List promo codes for an event
// @Description Screen: Host > Event Promotions. Lists promo codes and redemption counts.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Success 200 {array} responses.PromoCodeResponse "Promo codes"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/promo-codes [get]
func (c *PromoCodeController) List(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, err := c.service.List(ctx.Request.Context(), actorID, eventID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Promo codes retrieved", list)
}

// UpdatePromoCode godoc
// @Summary [Step 6] Update a promo code
// @Description Screen: Host > Event Promotions. Updates usage caps, active status, validity window, or minimum order.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param promo_id path string true "Promo Code ID (UUID)"
// @Param request body requests.PromoCodeUpdateRequest true "Promo update fields"
// @Success 200 {object} responses.PromoCodeResponse "Updated"
// @Failure 400 {object} responses.ErrorResponse "Invalid update payload"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event or promo code not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/promo-codes/{promo_id} [put]
func (c *PromoCodeController) Update(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	promoID, ok := parseUUIDParam(ctx, "promo_id", "promo code")
	if !ok {
		return
	}
	var req requests.PromoCodeUpdateRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Update(ctx.Request.Context(), actorID, eventID, promoID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Promo code updated", res)
}

// DeletePromoCode godoc
// @Summary [Step 7] Delete a promo code
// @Description Screen: Host > Event Promotions. Deletes a promo code belonging to this event.
// @Tags 08 · Host Ticket Tiers & Promo Codes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param promo_id path string true "Promo Code ID (UUID)"
// @Success 200 {object} responses.Response "Deleted"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event or promo code not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/promo-codes/{promo_id} [delete]
func (c *PromoCodeController) Delete(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	promoID, ok := parseUUIDParam(ctx, "promo_id", "promo code")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), actorID, eventID, promoID); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Promo code deleted", nil)
}

// ValidatePromoCode godoc
// @Summary [Step 1] Preview promo code discount before checkout
// @Description Screen: Bookings / Checkout. Validates a promo code against event, subtotal, and optional selected ticket_type_ids without consuming it (works for guests too; checks per-user limit when Bearer token is provided). Next: submit the order with promo_code in POST /orders.
// @Tags 04 · Ticket Checkout & Payment
// @Accept json
// @Produce json
// @Param request body requests.ValidatePromoRequest true "Promo code preview request"
// @Success 200 {object} responses.PromoValidationResponse "Promo preview"
// @Failure 400 {object} responses.ErrorResponse "Invalid or inapplicable promo code"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /promo-codes/validate [post]
func (c *PromoCodeController) Validate(ctx *gin.Context) {
	var req requests.ValidatePromoRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, _ := actorIDFromCtx(ctx)
	res, err := c.service.Validate(ctx.Request.Context(), userID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Promo code applied", res)
}
