package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type AffiliateCodeController struct {
	service serviceInterfaces.AffiliateCodeService
}

func NewAffiliateCodeController(s serviceInterfaces.AffiliateCodeService) *AffiliateCodeController {
	return &AffiliateCodeController{service: s}
}

// CreateAffiliateCode godoc
// @Summary Create an affiliate code
// @Description Organizer/co-organizer only. Creates a promo code tied to a partnership.
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Partnership ID"
// @Param request body requests.CreateAffiliateCodeRequest true "Code"
// @Success 201 {object} responses.AffiliateCodeResponse "Created"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 409 {object} responses.ErrorResponse "Code exists"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /partnerships/{id}/affiliate-codes [post]
func (c *AffiliateCodeController) Create(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "partnership")
	if !ok {
		return
	}
	var req requests.CreateAffiliateCodeRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Create(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Created(ctx, "Affiliate code created", res)
}

// ListAffiliateCodes godoc
// @Summary List affiliate codes for a partnership
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Partnership ID"
// @Success 200 {array} responses.AffiliateCodeResponse "Codes"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /partnerships/{id}/affiliate-codes [get]
func (c *AffiliateCodeController) List(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "partnership")
	if !ok {
		return
	}
	viewerID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.List(ctx.Request.Context(), viewerID, id)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Affiliate codes retrieved", res)
}
