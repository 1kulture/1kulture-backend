package controllers

import (
	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type UserController struct {
	userService interfaces.UserService
}

func NewUserController(userService interfaces.UserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

// GetProfile godoc
// @Summary [Step 1] Get my user profile
// @Description Screen: Profile / Checkout Prefill. Returns user details, roles, and verification state.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.UserResponse "Profile retrieved"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/profile [get]
func (c *UserController) GetProfile(ctx *gin.Context) {
	uid, ok := requireActorID(ctx)
	if !ok {
		return
	}

	result, err := c.userService.GetProfile(ctx.Request.Context(), uid)
	if err != nil {
		logger.WithRequest(ctx).Error("GetProfile failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Profile retrieved successfully", result)
}

// GetMe godoc
// @Summary [Step 3b] Fetch current authenticated user (/users/me)
// @Description Screen: App Bootstrap / Profile. Alias of GET /users/profile returning full user details, roles, and verification state for the authenticated Bearer token.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.UserResponse "Current user retrieved"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/me [get]
func (c *UserController) GetMe(ctx *gin.Context) {
	c.GetProfile(ctx)
}

// UpdateMe godoc
// @Summary [Step 2b] Update current authenticated user (/users/me)
// @Description Screen: Profile > Edit Profile. Alias of PUT /users/profile updating name, phone number, and avatar URL.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.UpdateProfileRequest true "Updated profile fields"
// @Success 200 {object} responses.UserResponse "User updated"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/me [put]
func (c *UserController) UpdateMe(ctx *gin.Context) {
	c.UpdateProfile(ctx)
}

// UpdateProfile godoc
// @Summary [Step 2] Update my user profile
// @Description Screen: Profile > Edit Profile. Updates name, phone number, and avatar URL.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.UpdateProfileRequest true "Updated profile fields"
// @Success 200 {object} responses.UserResponse "Profile updated"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/profile [put]
func (c *UserController) UpdateProfile(ctx *gin.Context) {
	var req requests.UpdateProfileRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	uid, ok := requireActorID(ctx)
	if !ok {
		return
	}

	result, err := c.userService.UpdateProfile(ctx.Request.Context(), uid, &req)
	if err != nil {
		logger.WithRequest(ctx).Error("UpdateProfile failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Profile updated successfully", result)
}

// UpdateRole godoc
// @Summary [Step 1] Switch or add Host/Vendor role
// @Description Screen: Host Onboarding > Become an Organizer. Grants 'event_manager' or 'vendor' role to the authenticated account. Next: submit KYC via POST /users/kyc or go to GET /host/dashboard.
// @Tags 06 · Host Onboarding & Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.UpdateRoleRequest true "Role name (vendor | event_manager)"
// @Success 200 {object} responses.Response "Role updated"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Role not found"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/role [post]
func (c *UserController) UpdateRole(ctx *gin.Context) {
	var req requests.UpdateRoleRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	uid, ok := requireActorID(ctx)
	if !ok {
		return
	}

	if err := c.userService.UpdateRole(ctx.Request.Context(), uid, &req); err != nil {
		logger.WithRequest(ctx).Error("UpdateRole failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Role updated successfully", nil)
}

// SubmitKYC godoc
// @Summary [Step 2] Submit KYC verification documents
// @Description Screen: Host Onboarding > Identity / Business Verification. Submits ID documents and URLs for organizer/vendor verification. Next: poll GET /users/kyc/status.
// @Tags 06 · Host Onboarding & Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.KYCRequest true "KYC submission payload"
// @Success 201 {object} responses.KYCResponse "KYC submitted"
// @Failure 400 {object} responses.ErrorResponse "Invalid role ID"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "Role not found"
// @Failure 409 {object} responses.ErrorResponse "KYC verification already pending"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/kyc [post]
func (c *UserController) SubmitKYC(ctx *gin.Context) {
	var req requests.KYCRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	uid, ok := requireActorID(ctx)
	if !ok {
		return
	}

	result, err := c.userService.SubmitKYC(ctx.Request.Context(), uid, &req)
	if err != nil {
		logger.WithRequest(ctx).Error("SubmitKYC failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.Created(ctx, "KYC submitted successfully", result)
}

// GetKYCStatus godoc
// @Summary [Step 3] Check KYC verification status
// @Description Screen: Host Onboarding > Verification Status. Retrieves latest KYC review status (pending / approved / rejected). Next: load GET /host/dashboard.
// @Tags 06 · Host Onboarding & Dashboard
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.KYCResponse "KYC status"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 404 {object} responses.ErrorResponse "No KYC submission found"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /users/kyc/status [get]
func (c *UserController) GetKYCStatus(ctx *gin.Context) {
	uid, ok := requireActorID(ctx)
	if !ok {
		return
	}

	result, err := c.userService.GetKYCStatus(ctx.Request.Context(), uid)
	if err != nil {
		logger.WithRequest(ctx).Error("GetKYCStatus failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "KYC status retrieved successfully", result)
}
