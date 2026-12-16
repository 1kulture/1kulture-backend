package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type InterestController struct {
	service serviceInterfaces.InterestService
}

func NewInterestController(s serviceInterfaces.InterestService) *InterestController {
	return &InterestController{service: s}
}

// ListCategories godoc
// @Summary [Step 4] List active event interest categories
// @Description Screen: Onboarding > Event Interests Picker & Home Filter Sheet. Public endpoint returning seeded categories (Concert, Party, Tech, Food & Drink, etc.). Next: authenticated users save selections via PUT /users/me/interests or filter GET /events?category=.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Success 200 {array} responses.EventCategoryResponse "Categories"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /categories [get]
func (c *InterestController) ListCategories(ctx *gin.Context) {
	res, err := c.service.ListCategories(ctx.Request.Context())
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Categories retrieved", res)
}

// GetMyInterests godoc
// @Summary [Step 5] Get my saved event interests
// @Description Screen: Onboarding > Event Interests Picker / Settings. Returns category slugs previously selected by the user.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.UserInterestsResponse "User interests"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/me/interests [get]
func (c *InterestController) GetMine(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.GetMyInterests(ctx.Request.Context(), userID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Interests retrieved", res)
}

// UpdateMyInterests godoc
// @Summary [Step 5b] Save my selected event interests
// @Description Screen: Onboarding > Event Interests Picker. Replaces user's preferred categories (powers GET /events?personalized=true). Send an empty array to clear interests. Next: call GET /events?personalized=true.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.UpdateInterestsRequest true "Selected category slugs"
// @Success 200 {object} responses.UserInterestsResponse "Updated interests"
// @Failure 400 {object} responses.ErrorResponse "Invalid category slug(s)"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/me/interests [put]
func (c *InterestController) UpdateMine(ctx *gin.Context) {
	var req requests.UpdateInterestsRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.UpdateMyInterests(ctx.Request.Context(), userID, &req)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Interests updated", res)
}
