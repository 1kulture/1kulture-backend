package services

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/models"
	"github.com/1kulture/1kulture-backend/internal/repositories/interfaces"
	"github.com/1kulture/1kulture-backend/internal/requests"
	"github.com/1kulture/1kulture-backend/internal/utils/email"
	"github.com/1kulture/1kulture-backend/internal/utils/jwt"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestMain(m *testing.M) {
	logger.Init("test")
	os.Exit(m.Run())
}

type stubUserRepo struct {
	interfaces.UserRepository
	users map[string]*models.User
}

func (s *stubUserRepo) FindByEmail(ctx context.Context, em string) (*models.User, error) {
	return s.users[em], nil
}

func (s *stubUserRepo) Create(ctx context.Context, u *models.User) error {
	u.ID = uuid.New()
	s.users[u.Email] = u
	return nil
}

func (s *stubUserRepo) UpdateLastLogin(ctx context.Context, id uuid.UUID, t time.Time) error {
	return nil
}

type stubRoleRepo struct {
	interfaces.RoleRepository
}

func (s *stubRoleRepo) FindByName(ctx context.Context, name string) (*models.Role, error) {
	return &models.Role{BaseModel: models.BaseModel{ID: uuid.New()}, Name: name}, nil
}

func (s *stubRoleRepo) AssignRoleToUser(ctx context.Context, uid, rid uuid.UUID) error {
	return nil
}

func (s *stubRoleRepo) GetUserRoles(ctx context.Context, uid uuid.UUID) ([]models.Role, error) {
	return []models.Role{{Name: "guest"}}, nil
}

type stubEmailVerifRepo struct {
	interfaces.EmailVerificationRepository
}

func (s *stubEmailVerifRepo) Create(ctx context.Context, v *models.EmailVerification) error {
	return nil
}

type stubRefreshTokenRepo struct {
	interfaces.RefreshTokenRepository
}

func (s *stubRefreshTokenRepo) Create(ctx context.Context, t *models.RefreshToken) error {
	return nil
}

type stubAuditLogRepo struct {
	interfaces.AuditLogRepository
}

func (s *stubAuditLogRepo) Create(ctx context.Context, l *models.AuditLog) error {
	return nil
}

type stubPasswordResetRepo struct {
	interfaces.PasswordResetRepository
	byUser map[uuid.UUID]*models.PasswordReset
}

func (s *stubPasswordResetRepo) Create(ctx context.Context, pr *models.PasswordReset) error {
	if pr.ID == uuid.Nil {
		pr.ID = uuid.New()
	}
	s.byUser[pr.UserID] = pr
	return nil
}

func (s *stubPasswordResetRepo) FindByUserID(ctx context.Context, uid uuid.UUID) (*models.PasswordReset, error) {
	return s.byUser[uid], nil
}

func (s *stubPasswordResetRepo) MarkAsUsed(ctx context.Context, id uuid.UUID, usedAt time.Time) error {
	for _, pr := range s.byUser {
		if pr.ID == id {
			pr.UsedAt = &usedAt
		}
	}
	return nil
}

func (s *stubUserRepo) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	for _, u := range s.users {
		if u.ID == id {
			u.PasswordHash = hash
		}
	}
	return nil
}

func (s *stubRefreshTokenRepo) RevokeAllForUser(ctx context.Context, uid uuid.UUID) error {
	return nil
}

type memEmailVerifRepo struct {
	interfaces.EmailVerificationRepository
	items []*models.EmailVerification
}

func (s *memEmailVerifRepo) Create(ctx context.Context, v *models.EmailVerification) error {
	if v.ID == uuid.Nil {
		v.ID = uuid.New()
	}
	s.items = append(s.items, v)
	return nil
}

func TestAuthService_SignUp(t *testing.T) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			BCryptCost:          bcrypt.MinCost,
			VerificationTimeout: time.Hour,
		},
	}
	jwtManager := jwt.NewJWTManager("secret", "refresh", "issuer", "aud", 15*time.Minute, 24*time.Hour)
	emailService := email.NewEmailService(&config.EmailConfig{
		TemplatesPath: ".",
	})

	userRepo := &stubUserRepo{users: make(map[string]*models.User)}
	roleRepo := &stubRoleRepo{}
	emailVerifRepo := &stubEmailVerifRepo{}
	refreshTokenRepo := &stubRefreshTokenRepo{}
	auditLogRepo := &stubAuditLogRepo{}

	authSvc := NewAuthService(
		userRepo,
		roleRepo,
		nil,
		refreshTokenRepo,
		emailVerifRepo,
		auditLogRepo,
		jwtManager,
		emailService,
		cfg,
		nil, // db == nil to bypass tx creation just to unit test the flow
	)

	req := &requests.SignUpRequest{
		Email:       "test@example.com",
		Password:    "Password123!",
		FirstName:   "Test",
		LastName:    "User",
		PhoneNumber: "1234567890",
		Role:        "guest",
	}

	resp, err := authSvc.SignUp(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error during signup, got %v", err)
	}
	if resp == nil {
		t.Fatalf("expected response, got nil")
	}

	if resp.User.Email != req.Email {
		t.Errorf("expected email %s, got %s", req.Email, resp.User.Email)
	}

	if resp.AccessToken == "" {
		t.Error("expected access token to be generated")
	}
}

func TestAuthService_SignIn(t *testing.T) {
	cfg := &config.Config{
		Security: config.SecurityConfig{
			BCryptCost:          bcrypt.MinCost,
			VerificationTimeout: time.Hour,
		},
	}
	jwtManager := jwt.NewJWTManager("secret", "refresh", "issuer", "aud", 15*time.Minute, 24*time.Hour)

	userRepo := &stubUserRepo{users: make(map[string]*models.User)}

	// Seed user
	hash, _ := bcrypt.GenerateFromPassword([]byte("Password123!"), bcrypt.MinCost)
	now := time.Now()
	userRepo.users["test@example.com"] = &models.User{
		BaseModel:       models.BaseModel{ID: uuid.New()},
		Email:           "test@example.com",
		PasswordHash:    string(hash),
		Status:          models.UserStatusActive,
		EmailVerifiedAt: &now,
	}

	authSvc := NewAuthService(
		userRepo,
		&stubRoleRepo{},
		nil,
		&stubRefreshTokenRepo{},
		&stubEmailVerifRepo{},
		&stubAuditLogRepo{},
		jwtManager,
		email.NewEmailService(&config.EmailConfig{TemplatesPath: "."}),
		cfg,
		nil,
	)

	req := &requests.SignInRequest{
		Email:    "test@example.com",
		Password: "Password123!",
	}

	resp, err := authSvc.SignIn(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error during signin, got %v", err)
	}
	if resp == nil {
		t.Fatalf("expected response, got nil")
	}
	if resp.User.Email != "test@example.com" {
		t.Errorf("expected email to match")
	}
}

func TestAuthService_ForgotPasswordAndResendVerificationWithoutSMTP(t *testing.T) {
	t.Setenv("ENVIRONMENT", "production")

	cfg := &config.Config{
		Security: config.SecurityConfig{
			BCryptCost:           bcrypt.MinCost,
			VerificationTimeout:  30 * time.Minute,
			PasswordResetTimeout: time.Hour,
		},
	}
	jwtManager := jwt.NewJWTManager("secret", "refresh", "issuer", "aud", 15*time.Minute, 24*time.Hour)

	// Unconfigured SMTP + nonexistent TemplatesPath replicates Render without SMTP configured.
	emailService := email.NewEmailService(&config.EmailConfig{
		TemplatesPath: "/nonexistent/templates",
	})

	userID := uuid.New()
	userRepo := &stubUserRepo{
		users: map[string]*models.User{
			"anietiejesse+1@gmail.com": {
				BaseModel: models.BaseModel{ID: userID},
				Email:     "anietiejesse+1@gmail.com",
				Status:    models.UserStatusPending,
			},
		},
	}
	passwordResetRepo := &stubPasswordResetRepo{byUser: make(map[uuid.UUID]*models.PasswordReset)}
	emailVerifRepo := &memEmailVerifRepo{}

	authSvc := NewAuthService(
		userRepo,
		&stubRoleRepo{},
		passwordResetRepo,
		&stubRefreshTokenRepo{},
		emailVerifRepo,
		&stubAuditLogRepo{},
		jwtManager,
		emailService,
		cfg,
		nil,
	)

	// 1. ForgotPassword succeeds instead of returning 500 when SMTP/templates are unavailable,
	// persists OTP, and completes VerifyPasswordResetOTP + ResetPassword.
	if err := authSvc.ForgotPassword(context.Background(), &requests.ForgotPasswordRequest{
		Email: "AnietieJesse+1@gmail.com",
	}); err != nil {
		t.Fatalf("expected ForgotPassword to succeed gracefully, got %v", err)
	}
	reset := passwordResetRepo.byUser[userID]
	if reset == nil || len(reset.Token) != 4 {
		t.Fatalf("expected 4-digit password reset token persisted, got %+v", reset)
	}
	// Verify via channel="change_password" (shared VerifyEmail/VerifyOTP path) before resetting password.
	if err := authSvc.VerifyEmail(context.Background(), &requests.VerifyEmailRequest{
		Email:   "anietiejesse+1@gmail.com",
		Code:    reset.Token,
		Channel: "change_password",
	}); err != nil {
		t.Fatalf("expected VerifyEmail with channel=change_password to verify password reset OTP: %v", err)
	}
	if err := authSvc.VerifyPasswordResetOTP(context.Background(), &requests.VerifyPasswordResetOTPRequest{
		Email: "anietiejesse+1@gmail.com",
		Code:  reset.Token,
	}); err != nil {
		t.Fatalf("expected VerifyPasswordResetOTP to pass: %v", err)
	}
	if err := authSvc.ResetPassword(context.Background(), &requests.ResetPasswordRequest{
		Email:       "anietiejesse+1@gmail.com",
		Code:        reset.Token,
		NewPassword: "NewPassword123!",
	}); err != nil {
		t.Fatalf("expected ResetPassword to pass: %v", err)
	}

	// Non-existent email also returns nil without leaking or failing.
	if err := authSvc.ForgotPassword(context.Background(), &requests.ForgotPasswordRequest{
		Email: "nobody@example.com",
	}); err != nil {
		t.Fatalf("expected ForgotPassword for missing email to succeed, got %v", err)
	}

	// 2. ResendVerification supports channel="password_reset" (dispatches reset OTP even if already verified)
	now := time.Now()
	userRepo.users["anietiejesse+1@gmail.com"].EmailVerifiedAt = &now
	if err := authSvc.ResendVerification(context.Background(), &requests.ResendVerificationRequest{
		Email:   "anietiejesse+1@gmail.com",
		Channel: "password_reset",
	}); err != nil {
		t.Fatalf("expected ResendVerification with channel=password_reset to succeed: %v", err)
	}

	// 3. ResendVerification default signup channel stores fresh OTP and succeeds without SMTP/templates.
	userRepo.users["anietiejesse+1@gmail.com"].EmailVerifiedAt = nil
	if err := authSvc.ResendVerification(context.Background(), &requests.ResendVerificationRequest{
		Email: "AnietieJesse+1@gmail.com",
	}); err != nil {
		t.Fatalf("expected ResendVerification to succeed gracefully, got %v", err)
	}
	if len(emailVerifRepo.items) != 1 || len(emailVerifRepo.items[0].Code) != 4 {
		t.Fatalf("expected 4-digit email verification code persisted, got %+v", emailVerifRepo.items)
	}

	// Verified account on signup channel returns clean conflict message instead of 500.
	userRepo.users["anietiejesse+1@gmail.com"].EmailVerifiedAt = &now
	if err := authSvc.ResendVerification(context.Background(), &requests.ResendVerificationRequest{
		Email: "anietiejesse+1@gmail.com",
	}); err == nil || err.Error() != "email already verified" {
		t.Fatalf("expected 'email already verified', got %v", err)
	}
}
