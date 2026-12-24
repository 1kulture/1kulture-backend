package controllers

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"
	"github.com/1kulture/1kulture-backend/internal/utils/validator"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// viewerIDFromCtx returns the authenticated user's ID from context, or nil.
func viewerIDFromCtx(ctx *gin.Context) *uuid.UUID {
	v, ok := ctx.Get("user_id")
	if !ok {
		return nil
	}
	id, ok := v.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return nil
	}
	return &id
}

// actorIDFromCtx returns the authenticated user's ID and true, or uuid.Nil and false.
func actorIDFromCtx(ctx *gin.Context) (uuid.UUID, bool) {
	v, ok := ctx.Get("user_id")
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	if !ok || id == uuid.Nil {
		return uuid.Nil, false
	}
	return id, true
}

// requireActorID extracts the authenticated user ID or responds with 401 Unauthorized.
func requireActorID(ctx *gin.Context) (uuid.UUID, bool) {
	id, ok := actorIDFromCtx(ctx)
	if !ok {
		response.Unauthorized(ctx, "User authentication is required", nil)
		return uuid.Nil, false
	}
	return id, true
}

// parsePagination parses page and per_page query parameters safely, avoiding 0/negative values.
func parsePagination(ctx *gin.Context, defaultPerPage int) (int, int) {
	if defaultPerPage < 1 {
		defaultPerPage = 20
	}
	page, err := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		page = 1
	}
	perPage, err := strconv.Atoi(ctx.DefaultQuery("per_page", strconv.Itoa(defaultPerPage)))
	if err != nil || perPage < 1 {
		perPage = defaultPerPage
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

// parseUUIDParam validates a URL path parameter as UUID and writes a 400 error if invalid.
func parseUUIDParam(ctx *gin.Context, paramName, label string) (uuid.UUID, bool) {
	raw := strings.TrimSpace(ctx.Param(paramName))
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		response.BadRequest(ctx, fmt.Sprintf("Invalid %s id: expected a valid UUID", label), validator.ValidationErrors{{
			Field:   paramName,
			Message: fmt.Sprintf("%s must be a valid UUID (e.g. 550e8400-e29b-41d4-a716-446655440000)", label),
			Tag:     "uuid",
			Value:   raw,
		}})
		return uuid.Nil, false
	}
	return id, true
}

// bindAndValidate binds JSON request body and validates struct tags with clear field-level messages.
func bindAndValidate(ctx *gin.Context, req interface{}) bool {
	if err := ctx.ShouldBindJSON(req); err != nil {
		response.ValidationError(ctx, validator.TranslateBindError(err))
		return false
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return false
	}
	return true
}

// bindOptionalAndValidate binds an optional JSON body (allowing EOF) and validates struct tags if provided.
func bindOptionalAndValidate(ctx *gin.Context, req interface{}) bool {
	if err := ctx.ShouldBindJSON(req); err != nil && !errors.Is(err, io.EOF) {
		response.ValidationError(ctx, validator.TranslateBindError(err))
		return false
	}
	if errs := validator.Struct(req); errs != nil {
		response.ValidationError(ctx, errs)
		return false
	}
	return true
}

// handleDomainError maps service/repository errors to accurate, safe HTTP status codes without leaking DB errors.
func handleDomainError(ctx *gin.Context, err error) {
	if err == nil {
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		response.NotFound(ctx, "Resource not found")
		return
	}

	msg := err.Error()
	lower := strings.ToLower(msg)

	switch {
	case strings.Contains(lower, "unauthorized") || strings.Contains(lower, "not authenticated") || strings.Contains(lower, "invalid refresh token") || strings.Contains(lower, "invalid credentials"):
		response.Unauthorized(ctx, msg, nil)
	case lower == "forbidden" || strings.Contains(lower, "forbidden") || strings.Contains(lower, "not permitted") || strings.Contains(lower, "only organizers") || strings.Contains(lower, "only the "):
		response.Forbidden(ctx, msg)
	case strings.Contains(lower, "sqlstate 23505") || strings.Contains(lower, "duplicate key value"):
		logger.WithRequest(ctx).Warnf("Unique constraint conflict: %v", err)
		response.Conflict(ctx, "Resource already exists", nil)
	case strings.Contains(lower, "sqlstate 23503") || strings.Contains(lower, "violates foreign key constraint"):
		logger.WithRequest(ctx).Warnf("Foreign key constraint violation: %v", err)
		response.BadRequest(ctx, "Referenced resource does not exist", nil)
	case strings.Contains(lower, "provider unavailable") || strings.Contains(lower, "payment provider not configured"):
		logger.WithRequest(ctx).Errorf("Upstream provider unavailable: %v", err)
		response.ServiceUnavailable(ctx, "Payment service is temporarily unavailable. Please try again.")
	case isInternalInfraError(lower):
		logger.WithRequest(ctx).Errorf("Internal service error: %v", err)
		response.InternalServerError(ctx, "An unexpected error occurred while processing your request")
	case strings.Contains(lower, "not found") || strings.Contains(lower, "no override") || (strings.HasPrefix(lower, "no ") && strings.Contains(lower, " found")):
		response.NotFound(ctx, msg)
	case strings.Contains(lower, "already ") || strings.Contains(lower, "duplicate"):
		response.Conflict(ctx, msg, nil)
	default:
		response.BadRequest(ctx, msg, nil)
	}
}

func isInternalInfraError(lower string) bool {
	return strings.HasPrefix(lower, "failed to ") ||
		strings.Contains(lower, "sqlstate") ||
		strings.Contains(lower, "pq:") ||
		strings.Contains(lower, "connection refused") ||
		strings.Contains(lower, "deadlock")
}
