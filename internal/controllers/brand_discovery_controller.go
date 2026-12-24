package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type BrandDiscoveryController struct {
	service serviceInterfaces.BrandDiscoveryService
}

func NewBrandDiscoveryController(s serviceInterfaces.BrandDiscoveryService) *BrandDiscoveryController {
	return &BrandDiscoveryController{service: s}
}

// DiscoverEvents godoc
// @Summary Discover events open for partnerships
// @Description Brand-facing discovery with partnership-specific filters.
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param category query string false "Category"
// @Param city query string false "City"
// @Param country query string false "Country"
// @Param partnership_type query string false "Partnership type (cash_sponsorship, product_sponsorship, ...)"
// @Param min_audience query int false "Minimum expected attendees"
// @Param max_audience query int false "Maximum expected attendees"
// @Param start_from query string false "RFC3339 start filter"
// @Param start_to query string false "RFC3339 end filter"
// @Param search query string false "Search title/summary"
// @Param page query int false "Page"
// @Param per_page query int false "Per page"
// @Success 200 {array} responses.EventSummaryResponse "Events"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /brands/discover [get]
func (c *BrandDiscoveryController) DiscoverEvents(ctx *gin.Context) {
	page, perPage := parsePagination(ctx, 20)
	minAud, _ := strconv.Atoi(ctx.DefaultQuery("min_audience", "0"))
	maxAud, _ := strconv.Atoi(ctx.DefaultQuery("max_audience", "0"))

	filter := serviceInterfaces.BrandDiscoveryFilter{
		Category:        ctx.Query("category"),
		City:            ctx.Query("city"),
		Country:         ctx.Query("country"),
		PartnershipType: ctx.Query("partnership_type"),
		MinAudience:     minAud,
		MaxAudience:     maxAud,
		StartFromISO:    ctx.Query("start_from"),
		StartToISO:      ctx.Query("start_to"),
		Search:          ctx.Query("search"),
		Page:            page,
		PerPage:         perPage,
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.DiscoverEvents(ctx.Request.Context(), userID, filter)
	if err != nil {
		logger.WithRequest(ctx).Error("DiscoverEvents: ", err)
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Events retrieved", list, page, perPage, total)
}

// RecommendedEvents godoc
// @Summary Recommended events for the brand
// @Description Uses brand's preferred categories.
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Limit" default(10)
// @Success 200 {array} responses.EventSummaryResponse "Events"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /brands/recommended [get]
func (c *BrandDiscoveryController) Recommended(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, err := c.service.Recommended(ctx.Request.Context(), userID, limit)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Recommended events retrieved", list)
}

// BrandDashboard godoc
// @Summary Brand dashboard
// @Description Active partnerships, pending requests, available events.
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.BrandDashboardResponse "Dashboard"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /brands/dashboard [get]
func (c *BrandDiscoveryController) Dashboard(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Dashboard(ctx.Request.Context(), userID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Dashboard retrieved", res)
}

// BrandEventDetail godoc
// @Summary Get event detail (with partnership config) for a brand
// @Tags 13 · Brand Partnerships & Affiliates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.Response "Event + config"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /brands/events/{id} [get]
func (c *BrandDiscoveryController) EventDetail(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	event, cfg, err := c.service.GetEventDetail(ctx.Request.Context(), userID, eventID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Event retrieved", gin.H{
		"event":              event,
		"partnership_config": cfg,
	})
}
