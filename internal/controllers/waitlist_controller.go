package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type WaitlistController struct {
	waitlistService interfaces.WaitlistService
}

func NewWaitlistController(waitlistService interfaces.WaitlistService) *WaitlistController {
	return &WaitlistController{
		waitlistService: waitlistService,
	}
}

// AddToWaitlist godoc
// @Summary [Waitlist] Join launch waitlist
// @Description Screen: Landing / Waitlist. Submits email and category interest to the platform waitlist.
// @Tags 02 · Discover & Filter
// @Accept json
// @Produce json
// @Param request body requests.WaitlistRequest true "Waitlist request"
// @Success 201 {object} responses.Response "Added to waitlist"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /waitlist [post]
func (c *WaitlistController) AddToWaitlist(ctx *gin.Context) {
	var req requests.WaitlistRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.waitlistService.AddToWaitlist(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Error("AddToWaitlist failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.Created(ctx, "Successfully added to waitlist", nil)
}
