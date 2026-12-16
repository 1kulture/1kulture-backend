package controllers

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	repoInterfaces "github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"
	"github.com/1kulture/1kulture-backend/internal/utils/validator"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type EventController struct {
	eventService    serviceInterfaces.EventService
	interestService serviceInterfaces.InterestService
}

func NewEventController(eventService serviceInterfaces.EventService,
	interestService serviceInterfaces.InterestService) *EventController {
	return &EventController{
		eventService:    eventService,
		interestService: interestService,
	}
}

// ----------------------------------------------------------
// CRUD
// ----------------------------------------------------------

// CreateEvent godoc
// @Summary [Step 1] Create event draft (in_person / virtual / hybrid)
// @Description Screen: C01 Create Event. Creates a draft event (supports physical venues, virtual/meeting_type platforms like Google Meet / Zoom / Teams / Telegram / YouTube, or hybrid). Requires EventManager role. Next: add sessions via POST /events/{id}/occurrences or ticket tiers via POST /events/{id}/ticket-types, then publish via POST /events/{id}/publish.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.EventCreateRequest true "Event"
// @Success 201 {object} responses.EventResponse "Event created"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events [post]
func (c *EventController) Create(ctx *gin.Context) {
	var req requests.EventCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Create(ctx.Request.Context(), actorID, &req)
	if err != nil {
		logger.WithRequest(ctx).Error("CreateEvent failed: ", err)
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.Created(ctx, "Event created successfully", res)
}

// ListEvents godoc
// @Summary [Step 1] Discover, search & filter public events
// @Description Screen: Discover / Home Desktop & Location/Filter Modal. Public listing of published public events with min/max ticket price, free-ticket flag, remaining tickets, and follow status. Supports category, state, city, country, event_type (in_person|virtual|hybrid plus aliases physical|online), price_type (free|paid), search, date range, featured=true, and personalized=true (with JWT). Next: open Event Details via GET /events/{id} or GET /events/slug/{slug}.
// @Tags 02 · Discover & Filter
// @Accept json
// @Produce json
// @Param category query string false "Category slug (e.g. concerts, tech-events)"
// @Param state query string false "Venue state (e.g. Cross River, Akwa Ibom, Abuja)"
// @Param city query string false "Venue city (e.g. Calabar, Uyo, Lagos)"
// @Param country query string false "Venue country"
// @Param event_type query string false "in_person | virtual | hybrid (aliases: physical, online)"
// @Param price_type query string false "free | paid"
// @Param featured query bool false "Only featured events (true | false)"
// @Param search query string false "Search title, summary, or city"
// @Param organizer_id query string false "Organizer ID (with matching JWT to include own drafts)"
// @Param status query string false "Status filter (public requests default to published)"
// @Param start_from query string false "RFC3339 minimum start timestamp"
// @Param start_to query string false "RFC3339 maximum start timestamp"
// @Param personalized query bool false "Filter by authenticated user's saved interests"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Success 200 {array} responses.EventSummaryResponse "Events"
// @Failure 422 {object} responses.ErrorResponse "Invalid filter value"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events [get]
func (c *EventController) List(ctx *gin.Context) {
	page, perPage := parsePagination(ctx, 20)

	eventType := strings.ToLower(strings.TrimSpace(ctx.Query("event_type")))
	switch eventType {
	case "physical":
		eventType = "in_person"
	case "online":
		eventType = "virtual"
	case "", "in_person", "virtual", "hybrid":
	default:
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "event_type",
			Message: "event_type must be one of: in_person, virtual, hybrid (aliases: physical, online)",
			Tag:     "oneof",
			Value:   eventType,
		}})
		return
	}

	priceType := strings.ToLower(strings.TrimSpace(ctx.Query("price_type")))
	if priceType != "" && priceType != "free" && priceType != "paid" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "price_type",
			Message: "price_type must be one of: free, paid",
			Tag:     "oneof",
			Value:   priceType,
		}})
		return
	}

	status := strings.ToLower(strings.TrimSpace(ctx.Query("status")))
	if status != "" && status != "draft" && status != "published" && status != "postponed" && status != "cancelled" && status != "completed" && status != "archived" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "status",
			Message: "status must be one of: draft, published, postponed, cancelled, completed, archived",
			Tag:     "oneof",
			Value:   status,
		}})
		return
	}

	filter := repoInterfaces.EventListFilter{
		Category:   strings.TrimSpace(ctx.Query("category")),
		City:       strings.TrimSpace(ctx.Query("city")),
		VenueState: strings.TrimSpace(ctx.Query("state")),
		Country:    strings.TrimSpace(ctx.Query("country")),
		EventType:  eventType,
		PriceType:  priceType,
		Search:     strings.TrimSpace(ctx.Query("search")),
		Status:     status,
		Page:       page,
		PerPage:    perPage,
	}

	if featuredStr := strings.ToLower(strings.TrimSpace(ctx.Query("featured"))); featuredStr != "" {
		if featuredStr == "true" {
			v := true
			filter.Featured = &v
		} else if featuredStr == "false" {
			v := false
			filter.Featured = &v
		} else {
			response.ValidationError(ctx, validator.ValidationErrors{{
				Field:   "featured",
				Message: "featured must be true or false",
				Tag:     "boolean",
				Value:   featuredStr,
			}})
			return
		}
	}

	if v := strings.TrimSpace(ctx.Query("organizer_id")); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			response.ValidationError(ctx, validator.ValidationErrors{{
				Field:   "organizer_id",
				Message: "organizer_id must be a valid UUID",
				Tag:     "uuid",
				Value:   v,
			}})
			return
		}
		filter.OrganizerID = &id
	}

	if v := strings.TrimSpace(ctx.Query("start_from")); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			response.ValidationError(ctx, validator.ValidationErrors{{
				Field:   "start_from",
				Message: "start_from must be an ISO-8601 / RFC3339 timestamp (e.g. 2026-12-20T00:00:00Z)",
				Tag:     "datetime",
				Value:   v,
			}})
			return
		}
		filter.StartFrom = &t
	}

	if v := strings.TrimSpace(ctx.Query("start_to")); v != "" {
		t, err := time.Parse(time.RFC3339, v)
		if err != nil {
			response.ValidationError(ctx, validator.ValidationErrors{{
				Field:   "start_to",
				Message: "start_to must be an ISO-8601 / RFC3339 timestamp (e.g. 2026-12-31T23:59:59Z)",
				Tag:     "datetime",
				Value:   v,
			}})
			return
		}
		filter.StartTo = &t
	}

	viewerID := viewerIDFromCtx(ctx)
	personalized := ctx.DefaultQuery("personalized", "false") == "true"
	if personalized && viewerID != nil {
		slugs, err := c.interestService.GetInterestSlugs(ctx.Request.Context(), *viewerID)
		if err == nil && len(slugs) > 0 && filter.Category == "" {
			filter.Category = slugs[0]
		}
	}

	list, total, err := c.eventService.List(ctx.Request.Context(), filter, viewerID)
	if err != nil {
		logger.WithRequest(ctx).Error("ListEvents failed: ", err)
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Events retrieved successfully", list, page, perPage, total)
}

// ListMyEvents godoc
// @Summary [Step 5] List all my hosted events (drafts, published, completed)
// @Description Screen: Host > Events. Lists all events organized by the authenticated user across statuses with ticket pricing and remaining capacity summary. Next: create via POST /events or manage tickets via POST /events/{id}/ticket-types.
// @Tags 06 · Host Onboarding & Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param status query string false "Filter by status (draft | published | postponed | cancelled | completed | archived)"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Success 200 {array} responses.EventSummaryResponse "Host events"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Invalid status filter"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/me [get]
func (c *EventController) ListMine(ctx *gin.Context) {
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	status := strings.ToLower(strings.TrimSpace(ctx.Query("status")))
	if status != "" && status != "draft" && status != "published" && status != "postponed" && status != "cancelled" && status != "completed" && status != "archived" {
		response.ValidationError(ctx, validator.ValidationErrors{{
			Field:   "status",
			Message: "status must be one of: draft, published, postponed, cancelled, completed, archived",
			Tag:     "oneof",
			Value:   status,
		}})
		return
	}
	list, total, err := c.eventService.ListMyEvents(ctx.Request.Context(), actorID, status, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Your events retrieved successfully", list, page, perPage, total)
}

// ListSavedEvents godoc
// @Summary [Step 4] List my saved / followed events
// @Description Screen: Saved Events. Lists events bookmarked/followed by the signed-in user via POST /events/{id}/follow.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Success 200 {array} responses.EventSummaryResponse "Saved events"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/saved [get]
func (c *EventController) ListSaved(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	list, total, err := c.eventService.ListSavedEvents(ctx.Request.Context(), userID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Saved events retrieved successfully", list, page, perPage, total)
}

// GetEvent godoc
// @Summary [Step 1] Get full event details by ID
// @Description Screen: Event Details Page. Returns full description, venue/virtual meeting details, occurrences, co-organizers, and follow status (public if published; organizer-only if draft). Next: load ticket tiers via GET /events/{id}/ticket-types.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {object} responses.EventResponse "Event"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id} [get]
func (c *EventController) GetByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	res, err := c.eventService.GetByID(ctx.Request.Context(), id, viewerIDFromCtx(ctx))
	if err != nil {
		response.NotFound(ctx, "Event not found")
		return
	}
	response.OK(ctx, "Event retrieved successfully", res)
}

// GetEventBySlug godoc
// @Summary [Step 1b] Get full event details by slug
// @Description Screen: Event Details URL Route (/events/slug/{slug}). Next: load ticket tiers via GET /events/{id}/ticket-types.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Param slug path string true "Event slug"
// @Success 200 {object} responses.EventResponse "Event"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/slug/{slug} [get]
func (c *EventController) GetBySlug(ctx *gin.Context) {
	slug := ctx.Param("slug")
	res, err := c.eventService.GetBySlug(ctx.Request.Context(), slug, viewerIDFromCtx(ctx))
	if err != nil {
		response.NotFound(ctx, "Event not found")
		return
	}
	response.OK(ctx, "Event retrieved successfully", res)
}

// UpdateEvent godoc
// @Summary [Step 2] Update draft/published event details
// @Description Screen: Host > Edit Event. Updates title, venue, virtual platform/URL, schedule, refund policy, or visibility.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.EventUpdateRequest true "Update"
// @Success 200 {object} responses.EventResponse "Event updated"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id} [put]
func (c *EventController) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.EventUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Update(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		if err.Error() == "forbidden" {
			response.Forbidden(ctx, "You cannot modify this event")
			return
		}
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Event updated successfully", res)
}

// DeleteEvent godoc
// @Summary [Step 12] Delete event
// @Description Screen: Host > Event Settings. Soft-deletes an event owned by the authenticated organizer.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.Response "Event deleted"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id} [delete]
func (c *EventController) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	if err := c.eventService.Delete(ctx.Request.Context(), actorID, id); err != nil {
		if err.Error() == "forbidden" {
			response.Forbidden(ctx, "You cannot delete this event")
			return
		}
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Event deleted successfully", nil)
}

// ----------------------------------------------------------
// Lifecycle
// ----------------------------------------------------------

// PublishEvent godoc
// @Summary [Step 6] Publish event live for ticket sales
// @Description Screen: Host > Create Event > Publish. Makes the event live and purchasable (make sure at least one ticket tier exists via POST /events/{id}/ticket-types first).
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.EventResponse "Event published"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/publish [post]
func (c *EventController) Publish(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Publish(ctx.Request.Context(), actorID, id)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Event published successfully", res)
}

// UnpublishEvent godoc
// @Summary [Step 7] Unpublish event back to draft
// @Description Screen: Host > Event Settings. Moves event back to draft and pauses public ticket discovery.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.EventResponse "Event unpublished"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/unpublish [post]
func (c *EventController) Unpublish(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Unpublish(ctx.Request.Context(), actorID, id)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Event unpublished successfully", res)
}

// CancelEvent godoc
// @Summary [Step 9] Cancel event
// @Description Screen: Host > Event Settings > Cancel Event. Cancels the event with an organizer-provided reason.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.EventCancelRequest true "Cancel"
// @Success 200 {object} responses.EventResponse "Event cancelled"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/cancel [post]
func (c *EventController) Cancel(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.EventCancelRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Cancel(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Event cancelled successfully", res)
}

// PostponeEvent godoc
// @Summary [Step 8] Postpone event to new dates
// @Description Screen: Host > Event Settings > Postpone Event. Updates event dates and sets status to postponed.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.EventPostponeRequest true "Postpone"
// @Success 200 {object} responses.EventResponse "Event postponed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/postpone [post]
func (c *EventController) Postpone(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.EventPostponeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "Unauthenticated", nil)
		return
	}
	res, err := c.eventService.Postpone(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Event postponed successfully", res)
}

// ----------------------------------------------------------
// Occurrences
// ----------------------------------------------------------

// AddOccurrence godoc
// @Summary [Step 3] Add multi-day/session occurrence to event
// @Description Screen: Host > Create Event > Sessions. Adds a session date/venue/virtual link to an event.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.OccurrenceCreateRequest true "Occurrence"
// @Success 201 {object} responses.EventOccurrenceResponse "Occurrence added"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/occurrences [post]
func (c *EventController) AddOccurrence(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.OccurrenceCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	res, err := c.eventService.AddOccurrence(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.Created(ctx, "Occurrence added successfully", res)
}

// ListOccurrences godoc
// @Summary [Step 1c] List event sessions / occurrences
// @Description Screen: Event Details > Sessions. Public list of sessions for a multi-session event.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {array} responses.EventOccurrenceResponse "Occurrences"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/occurrences [get]
func (c *EventController) ListOccurrences(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	res, err := c.eventService.ListOccurrences(ctx.Request.Context(), id)
	if err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Occurrences retrieved successfully", res)
}

// UpdateOccurrence godoc
// @Summary [Step 3b] Update event occurrence
// @Description Screen: Host > Edit Event > Sessions. Updates a scheduled session.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param occ_id path string true "Occurrence ID"
// @Param request body requests.OccurrenceUpdateRequest true "Update"
// @Success 200 {object} responses.EventOccurrenceResponse "Updated"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/occurrences/{occ_id} [put]
func (c *EventController) UpdateOccurrence(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	occID, err := uuid.Parse(ctx.Param("occ_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid occurrence id", nil)
		return
	}
	var req requests.OccurrenceUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	res, err := c.eventService.UpdateOccurrence(ctx.Request.Context(), actorID, id, occID, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Occurrence updated successfully", res)
}

// DeleteOccurrence godoc
// @Summary [Step 3c] Delete event occurrence
// @Description Screen: Host > Edit Event > Sessions. Removes a session from an event.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param occ_id path string true "Occurrence ID"
// @Success 200 {object} responses.Response "Deleted"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/occurrences/{occ_id} [delete]
func (c *EventController) DeleteOccurrence(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	occID, err := uuid.Parse(ctx.Param("occ_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid occurrence id", nil)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.DeleteOccurrence(ctx.Request.Context(), actorID, id, occID); err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Occurrence deleted successfully", nil)
}

// ----------------------------------------------------------
// Co-organizers
// ----------------------------------------------------------

// AddCoOrganizer godoc
// @Summary [Step 4] Add co-organizer to event team
// @Description Screen: Host > Event Team. Grants co-organizer management permissions to another user.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.CoOrganizerAddRequest true "Co-organizer"
// @Success 201 {object} responses.EventCoOrganizerResponse "Added"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/co-organizers [post]
func (c *EventController) AddCoOrganizer(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.CoOrganizerAddRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	res, err := c.eventService.AddCoOrganizer(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.Created(ctx, "Co-organizer added successfully", res)
}

// ListCoOrganizers godoc
// @Summary [Step 4b] List event co-organizers
// @Description Screen: Host > Event Team. Lists assigned co-organizers.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {array} responses.EventCoOrganizerResponse "Co-organizers"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/co-organizers [get]
func (c *EventController) ListCoOrganizers(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	res, err := c.eventService.ListCoOrganizers(ctx.Request.Context(), id)
	if err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Co-organizers retrieved successfully", res)
}

// RemoveCoOrganizer godoc
// @Summary [Step 4c] Remove co-organizer
// @Description Screen: Host > Event Team. Revokes co-organizer access.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param user_id path string true "User ID"
// @Success 200 {object} responses.Response "Removed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/co-organizers/{user_id} [delete]
func (c *EventController) RemoveCoOrganizer(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	userID, err := uuid.Parse(ctx.Param("user_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid user id", nil)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.RemoveCoOrganizer(ctx.Request.Context(), actorID, id, userID); err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Co-organizer removed successfully", nil)
}

// ----------------------------------------------------------
// Staff
// ----------------------------------------------------------

// AddStaff godoc
// @Summary [Step 5] Add gate / check-in staff to event
// @Description Screen: Host > Event Team > Gate Staff. Assigns a staff user permitted to scan and check in tickets.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param request body requests.StaffAddRequest true "Staff"
// @Success 201 {object} responses.EventStaffResponse "Staff added"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/staff [post]
func (c *EventController) AddStaff(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.StaffAddRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	res, err := c.eventService.AddStaff(ctx.Request.Context(), actorID, id, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.Created(ctx, "Staff added successfully", res)
}

// ListStaff godoc
// @Summary [Step 5b] List event gate staff
// @Description Screen: Host > Event Team > Gate Staff. Lists assigned gate scanners.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Success 200 {array} responses.EventStaffResponse "Staff"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/staff [get]
func (c *EventController) ListStaff(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	res, err := c.eventService.ListStaff(ctx.Request.Context(), id)
	if err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Staff retrieved successfully", res)
}

// RemoveStaff godoc
// @Summary [Step 5c] Remove gate / check-in staff
// @Description Screen: Host > Event Team > Gate Staff. Removes a staff user's scanner permission.
// @Tags 07 · Host Event Setup & Lifecycle
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param user_id path string true "User ID"
// @Success 200 {object} responses.Response "Removed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/staff/{user_id} [delete]
func (c *EventController) RemoveStaff(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	userID, err := uuid.Parse(ctx.Param("user_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid user id", nil)
		return
	}
	actorID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.RemoveStaff(ctx.Request.Context(), actorID, id, userID); err != nil {
		response.BadRequest(ctx, err.Error(), nil)
		return
	}
	response.OK(ctx, "Staff removed successfully", nil)
}

// ----------------------------------------------------------
// Follow
// ----------------------------------------------------------

// FollowEvent godoc
// @Summary [Step 3] Save / follow an event
// @Description Screen: Event Details / Discover Card Bookmark. Adds an event to the user's Saved Events list (GET /events/saved).
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.Response "Followed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/follow [post]
func (c *EventController) FollowEvent(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	userID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.FollowEvent(ctx.Request.Context(), userID, id); err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Event followed successfully", nil)
}

// UnfollowEvent godoc
// @Summary [Step 3b] Unsave / unfollow an event
// @Description Screen: Event Details / Saved Events. Removes an event from Saved Events.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Success 200 {object} responses.Response "Unfollowed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/follow [delete]
func (c *EventController) UnfollowEvent(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	userID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.UnfollowEvent(ctx.Request.Context(), userID, id); err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Event unfollowed successfully", nil)
}

// ListEventFollowers godoc
// @Summary [Step 4] List followers / saved audience for an event
// @Description Screen: Host > Event Audience. Organizer/co-organizer views users who saved/followed the event.
// @Tags 09 · Host Orders & Guest List
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID"
// @Param page query int false "Page"
// @Param per_page query int false "Per page"
// @Success 200 {array} responses.EventFollowerResponse "Followers"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/followers [get]
func (c *EventController) ListEventFollowers(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 20)
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.eventService.ListEventFollowers(ctx.Request.Context(), actorID, id, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Followers retrieved successfully", list, page, perPage, total)
}

// FollowOrganizer godoc
// @Summary [Step 5] Follow event organizer
// @Description Screen: Event Details > Organizer Profile. Subscribes to new events from this organizer.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param organizer_id path string true "Organizer ID"
// @Success 200 {object} responses.Response "Followed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /organizers/{organizer_id}/follow [post]
func (c *EventController) FollowOrganizer(ctx *gin.Context) {
	organizerID, err := uuid.Parse(ctx.Param("organizer_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid organizer id", nil)
		return
	}
	userID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.FollowOrganizer(ctx.Request.Context(), userID, organizerID); err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Organizer followed successfully", nil)
}

// UnfollowOrganizer godoc
// @Summary [Step 5b] Unfollow event organizer
// @Description Screen: Event Details > Organizer Profile. Unsubscribes from organizer updates.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param organizer_id path string true "Organizer ID"
// @Success 200 {object} responses.Response "Unfollowed"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /organizers/{organizer_id}/follow [delete]
func (c *EventController) UnfollowOrganizer(ctx *gin.Context) {
	organizerID, err := uuid.Parse(ctx.Param("organizer_id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid organizer id", nil)
		return
	}
	userID, _ := actorIDFromCtx(ctx)
	if err := c.eventService.UnfollowOrganizer(ctx.Request.Context(), userID, organizerID); err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.OK(ctx, "Organizer unfollowed successfully", nil)
}

// ----------------------------------------------------------
// Share
// ----------------------------------------------------------

// RecordShare godoc
// @Summary [Step 7] Track event share link
// @Description Screen: Event Details > Share Modal. Records a share action (optional auth) for analytics and returns share link metadata.
// @Tags 03 · Event Details & Saved
// @Accept json
// @Produce json
// @Param id path string true "Event ID"
// @Param request body requests.ShareRequest true "Channel"
// @Success 201 {object} responses.EventShareResponse "Share recorded"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/share [post]
func (c *EventController) RecordShare(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		response.BadRequest(ctx, "Invalid event id", nil)
		return
	}
	var req requests.ShareRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, "Invalid request body", err.Error())
		return
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return
	}
	res, err := c.eventService.RecordShare(ctx.Request.Context(), id, viewerIDFromCtx(ctx), &req, ctx.ClientIP(), ctx.Request.UserAgent())
	if err != nil {
		response.InternalServerError(ctx, err.Error())
		return
	}
	response.Created(ctx, "Share recorded successfully", res)
}
