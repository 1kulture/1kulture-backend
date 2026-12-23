package controllers

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/services/interfaces"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
	"github.com/1kulture/1kulture-backend/internal/utils/response"

	_ "github.com/1kulture/1kulture-backend/internal/responses"
)

type AuthController struct {
	authService interfaces.AuthService
}

func NewAuthController(authService interfaces.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// SignUp godoc
// @Summary [Step 1] Register account (Guest / Host / Vendor)
// @Description Screen: Select Type -> Create Account. Registers user with optional role ('guest' default, 'event_manager', or 'vendor') and emails a 4-digit OTP. Next: verify email via POST /auth/verify-email.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.SignUpRequest true "Registration payload (accept_terms must be true)"
// @Success 201 {object} responses.AuthResponse "Account created"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 409 {object} responses.ErrorResponse "Email already registered"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/signup [post]
func (c *AuthController) SignUp(ctx *gin.Context) {
	var req requests.SignUpRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	result, err := c.authService.SignUp(ctx.Request.Context(), &req)
	if err != nil {
		logger.WithRequest(ctx).Error("SignUp failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.Created(ctx, "Account created successfully", result)
}

// SignIn godoc
// @Summary [Step 3] Sign in & get JWT tokens
// @Description Screen: User Login. Authenticates email + password and returns access_token and refresh_token. Next: fetch categories (GET /categories), interests (GET /users/me/interests), or Discover feed (GET /events).
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.SignInRequest true "Login credentials"
// @Success 200 {object} responses.AuthResponse "Signed in"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 401 {object} responses.ErrorResponse "Invalid credentials or unverified email"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/signin [post]
func (c *AuthController) SignIn(ctx *gin.Context) {
	var req requests.SignInRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	result, err := c.authService.SignIn(ctx.Request.Context(), &req)
	if err != nil {
		logger.WithRequest(ctx).Warning("SignIn failed: ", err)
		switch err.Error() {
		case "invalid email or password":
			response.Unauthorized(ctx, "Invalid email or password", nil)
		case "email not verified":
			response.Unauthorized(ctx, "Email not verified", nil)
		case "account is not active":
			response.Unauthorized(ctx, "Account is not active", nil)
		default:
			handleDomainError(ctx, err)
		}
		return
	}

	response.OK(ctx, "Signed in successfully", result)
}

func resolvedChannelLabel(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "signup", "email_verification":
		return "signup"
	case "password_reset", "forgot_password", "reset_password":
		return "password_reset"
	case "change_password":
		return "change_password"
	default:
		return strings.ToLower(strings.TrimSpace(raw))
	}
}

func (c *AuthController) handleVerifyOTP(ctx *gin.Context) {
	var req requests.VerifyEmailRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.VerifyEmail(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Warning("VerifyEmail failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	ch := resolvedChannelLabel(req.Channel)
	msg := "Email verified successfully"
	if ch != "signup" {
		msg = "OTP verified successfully"
	}
	response.OK(ctx, msg, map[string]interface{}{
		"verified": true,
		"channel":  ch,
	})
}

// VerifyEmail godoc
// @Summary [Step 2] Verify email or password-flow OTP
// @Description Screen: Verification OTP. Validates 4-digit OTP by optional `channel` ('signup' default, 'email_verification', 'password_reset', 'forgot_password', 'reset_password', or 'change_password'). Next: sign in via POST /auth/signin (for signup) or POST /auth/reset-password (for password_reset/change_password).
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.VerifyEmailRequest true "Email, 4-digit code, and optional channel"
// @Success 200 {object} responses.Response "OTP verified (returns channel)"
// @Failure 400 {object} responses.ErrorResponse "Invalid or expired code"
// @Failure 409 {object} responses.ErrorResponse "Email already verified"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/verify-email [post]
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	c.handleVerifyOTP(ctx)
}

// VerifyOTP godoc
// @Summary [Step 2 / Recovery 2] Verify OTP by channel (signup / password_reset / change_password)
// @Description Screen: Shared Verification OTP modal. Unified OTP verifier supporting `channel`: 'signup' (default), 'email_verification', 'password_reset', 'forgot_password', 'reset_password', or 'change_password'.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.VerifyEmailRequest true "Email, 4-digit code, and channel"
// @Success 200 {object} responses.Response "OTP verified (returns channel)"
// @Failure 400 {object} responses.ErrorResponse "Invalid or expired code"
// @Failure 409 {object} responses.ErrorResponse "Email already verified"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/verify-otp [post]
func (c *AuthController) VerifyOTP(ctx *gin.Context) {
	c.handleVerifyOTP(ctx)
}

// ResendVerification godoc
// @Summary [Step 2b] Resend OTP code by channel
// @Description Screen: Verification OTP > Resend Code. Re-sends a fresh 4-digit OTP for `channel`: 'signup' (default) or 'password_reset' / 'change_password'.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.ResendVerificationRequest true "Email address and optional channel"
// @Success 200 {object} responses.Response "OTP code sent"
// @Failure 400 {object} responses.ErrorResponse "Bad request"
// @Failure 404 {object} responses.ErrorResponse "User not found"
// @Failure 409 {object} responses.ErrorResponse "Email already verified"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/resend-verification [post]
func (c *AuthController) ResendVerification(ctx *gin.Context) {
	var req requests.ResendVerificationRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.ResendVerification(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Warning("ResendVerification failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Verification code sent successfully", map[string]interface{}{
		"sent":    true,
		"channel": resolvedChannelLabel(req.Channel),
	})
}

// RefreshToken godoc
// @Summary [Session] Refresh JWT access token
// @Description Exchanges a valid refresh_token for a new access/refresh token pair.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} responses.TokenResponse "Token refreshed"
// @Failure 401 {object} responses.ErrorResponse "Invalid refresh token"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/refresh-token [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req requests.RefreshTokenRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	result, err := c.authService.RefreshToken(ctx.Request.Context(), &req)
	if err != nil {
		logger.WithRequest(ctx).Warning("RefreshToken failed: ", err)
		response.Unauthorized(ctx, "Invalid refresh token", nil)
		return
	}

	response.OK(ctx, "Token refreshed successfully", result)
}

// Logout godoc
// @Summary [Session] Logout & revoke refresh token
// @Description Screen: Profile > Logout. Revokes the current session's refresh token.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.LogoutRequest true "Refresh token to revoke"
// @Success 200 {object} responses.Response "Logged out"
// @Failure 401 {object} responses.ErrorResponse "Invalid refresh token"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	var req requests.LogoutRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.Logout(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Warning("Logout failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Logged out successfully", nil)
}

// ForgotPassword godoc
// @Summary [Recovery 1] Request password reset OTP
// @Description Screen: Forgot Password. Sends a 4-digit reset code if the email exists. Next: verify OTP via POST /auth/verify-password-reset.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.ForgotPasswordRequest true "Account email"
// @Success 200 {object} responses.Response "Reset code dispatched if account exists"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/forgot-password [post]
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	var req requests.ForgotPasswordRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.ForgotPassword(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Error("ForgotPassword failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	// Always return success (don't reveal if email exists)
	response.OK(ctx, "If the email exists, a password reset code has been sent", nil)
}

// VerifyPasswordResetOTP godoc
// @Summary [Recovery 2] Verify password reset OTP
// @Description Screen: Forgot Password > OTP Verification. Validates the 4-digit code before showing the new password form. Next: submit POST /auth/reset-password.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.VerifyPasswordResetOTPRequest true "Email and 4-digit reset code"
// @Success 200 {object} responses.Response "OTP verified"
// @Failure 400 {object} responses.ErrorResponse "Invalid or expired reset code"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/verify-password-reset [post]
func (c *AuthController) VerifyPasswordResetOTP(ctx *gin.Context) {
	var req requests.VerifyPasswordResetOTPRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.VerifyPasswordResetOTP(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Warning("VerifyPasswordResetOTP failed: ", err)
		response.BadRequest(ctx, "Invalid or expired reset code", nil)
		return
	}

	response.OK(ctx, "OTP verified successfully", nil)
}

// ResetPassword godoc
// @Summary [Recovery 3] Reset password using OTP
// @Description Screen: Change/Reset Password. Completes password reset using verified OTP code. Next: sign in via POST /auth/signin.
// @Tags 01 · Onboarding & Auth
// @Accept json
// @Produce json
// @Param request body requests.ResetPasswordRequest true "Email, 4-digit code, and new password"
// @Success 200 {object} responses.Response "Password reset"
// @Failure 400 {object} responses.ErrorResponse "Invalid or expired reset code"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/reset-password [post]
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	var req requests.ResetPasswordRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	if err := c.authService.ResetPassword(ctx.Request.Context(), &req); err != nil {
		logger.WithRequest(ctx).Warning("ResetPassword failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Password reset successfully", nil)
}

// ChangePassword godoc
// @Summary [Step 3] Change current user password
// @Description Screen: Profile > Change Password. Updates password after verifying current_password.
// @Tags 12 · Notifications & User Profile
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.ChangePasswordRequest true "Current and new password"
// @Success 200 {object} responses.Response "Password changed"
// @Failure 400 {object} responses.ErrorResponse "Incorrect current password or same password"
// @Failure 401 {object} responses.ErrorResponse "Unauthorized"
// @Failure 422 {object} responses.ErrorResponse "Field validation error"
// @Failure 500 {object} responses.ErrorResponse "Internal server error"
// @Router /auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	var req requests.ChangePasswordRequest
	if !bindAndValidate(ctx, &req) {
		return
	}

	userID, ok := requireActorID(ctx)
	if !ok {
		return
	}

	if err := c.authService.ChangePassword(ctx.Request.Context(), userID.String(), &req); err != nil {
		logger.WithRequest(ctx).Warning("ChangePassword failed: ", err)
		handleDomainError(ctx, err)
		return
	}

	response.OK(ctx, "Password changed successfully", nil)
}
