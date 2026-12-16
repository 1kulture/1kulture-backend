package controllers

import (
	"github.com/gin-gonic/gin"

	serviceInterfaces "github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type NotificationController struct {
	service serviceInterfaces.NotificationService
}

func NewNotificationController(s serviceInterfaces.NotificationService) *NotificationController {
	return &NotificationController{service: s}
}

// ListNotifications godoc
// @Summary [Step 1] List my notifications
// @Description Screen: Notifications. Returns paginated in-app notifications (optionally filtered to unread_only=true). Next: poll unread count via GET /notifications/unread-count or mark read via PUT /notifications/{id}/read.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param unread_only query bool false "Only unread"
// @Param page query int false "Page" default(1)
// @Param per_page query int false "Per page" default(20)
// @Success 200 {array} responses.NotificationResponse "Notifications"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /notifications [get]
func (c *NotificationController) List(ctx *gin.Context) {
	unreadOnly := ctx.DefaultQuery("unread_only", "false") == "true"
	page, perPage := parsePagination(ctx, 20)
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	list, total, err := c.service.List(ctx.Request.Context(), userID, unreadOnly, page, perPage)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.Paginated(ctx, "Notifications retrieved", list, page, perPage, total)
}

// CountUnread godoc
// @Summary [Step 2] Count unread notifications
// @Description Screen: App Header Badge. Returns unread notification count.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response "Count"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /notifications/unread-count [get]
func (c *NotificationController) CountUnread(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	count, err := c.service.CountUnread(ctx.Request.Context(), userID)
	if err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Unread count retrieved", gin.H{"count": count})
}

// MarkRead godoc
// @Summary [Step 3] Mark notification as read
// @Description Screen: Notifications. Marks a single notification read.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID (UUID)"
// @Success 200 {object} responses.Response "Marked"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /notifications/{id}/read [put]
func (c *NotificationController) MarkRead(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "notification")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.MarkRead(ctx.Request.Context(), userID, id); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Notification marked as read", nil)
}

// MarkAllRead godoc
// @Summary [Step 4] Mark all notifications as read
// @Description Screen: Notifications Header Action. Marks all notifications read for current user.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.Response "Marked"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /notifications/read-all [put]
func (c *NotificationController) MarkAllRead(ctx *gin.Context) {
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.MarkAllRead(ctx.Request.Context(), userID); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "All notifications marked as read", nil)
}

// DeleteNotification godoc
// @Summary [Step 5] Delete a notification
// @Description Screen: Notifications. Removes a notification owned by the user.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Notification ID (UUID)"
// @Success 200 {object} responses.Response "Deleted"
// @Failure 400 {object} responses.ErrorResponse "Invalid ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 403 {object} responses.ErrorResponse "Forbidden"
// @Failure 404 {object} responses.ErrorResponse "Not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /notifications/{id} [delete]
func (c *NotificationController) Delete(ctx *gin.Context) {
	id, ok := parseUUIDParam(ctx, "id", "notification")
	if !ok {
		return
	}
	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}
	if err := c.service.Delete(ctx.Request.Context(), userID, id); err != nil {
		handleDomainError(ctx, err)
		return
	}
	response.OK(ctx, "Notification deleted", nil)
}
