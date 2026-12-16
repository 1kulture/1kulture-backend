package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type CheckInController struct {
	service serviceInterfaces.CheckInService
}

func NewCheckInController(s serviceInterfaces.CheckInService) *CheckInController {
	return &CheckInController{service: s}
}

// ScanQR godoc
// @Summary [Step 1] Scan ticket QR code (Gate Check-In)
// @Description Screen: Host > Gate Scanner. Validates QR payload and marks ticket as used (organizer, co-organizer, or assigned gate staff). Next: refresh live attendance via GET /events/{id}/checkin/stats.
// @Tags 10 · Host Gate Scanner & Check-In
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.CheckInRequest true "QR payload scanned from ticket pass"
// @Success 200 {object} responses.CheckInResponse "Checked in"
// @Failure 400 {object} responses.ErrorResponse "Ticket already used, wrong event, or invalid QR"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden (host/staff only)"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/checkin/scan [post]
func (c *CheckInController) ScanQR(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.CheckInRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.ScanByQR(ctx.Request.Context(), actorID, eventID, &req, ctx.ClientIP())
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket checked in", res)
}

// ManualCheckIn godoc
// @Summary [Step 2] Manual check-in by ticket code
// @Description Screen: Host > Guest List / Gate Scanner fallback. Checks in an attendee manually by entering the TKT_ code.
// @Tags 10 · Host Gate Scanner & Check-In
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param request body requests.ManualCheckInRequest true "Ticket code and optional gate note"
// @Success 200 {object} responses.CheckInResponse "Checked in"
// @Failure 400 {object} responses.ErrorResponse "Already checked in or invalid ticket code"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 422 {object} responses.ErrorResponse "Validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/checkin/manual [post]
func (c *CheckInController) Manual(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	var req requests.ManualCheckInRequest
	if !bindAndValidate(ctx, &req) {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.ManualCheckIn(ctx.Request.Context(), actorID, eventID, &req, ctx.ClientIP())
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Ticket checked in", res)
}

// ListCheckIns godoc
// @Summary [Step 3] List check-in logs for an event
// @Description Screen: Host > Gate Scanner History. Returns paginated check-in records for an event.
// @Tags 10 · Host Gate Scanner & Check-In
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Items per page" default(50)
// @Success 200 {array} responses.CheckInRecordResponse "Check-in records"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/checkin [get]
func (c *CheckInController) List(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	page, perPage := parsePagination(ctx, 50)
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.ListCheckIns(ctx.Request.Context(), actorID, eventID, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Check-ins retrieved", list, page, perPage, total)
}

// CheckInStats godoc
// @Summary [Step 4] Live event attendance & check-in stats
// @Description Screen: Host > Gate Scanner Header. Returns total issued vs checked-in counts and check-in rate.
// @Tags 10 · Host Gate Scanner & Check-In
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Event ID (UUID)"
// @Success 200 {object} responses.CheckInStatsResponse "Attendance stats"
// @Failure 400 {object} responses.ErrorResponse "Invalid event ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Event not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /events/{id}/checkin/stats [get]
func (c *CheckInController) Stats(ctx *gin.Context) {
	eventID, ok := parseUUIDParam(ctx, "id", "event")
	if !ok {
		return
	}
	actorID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	res, err := c.service.Stats(ctx.Request.Context(), actorID, eventID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Stats retrieved", res)
}
