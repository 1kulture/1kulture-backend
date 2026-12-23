package email

import (
	"os"
	"testing"
	"time"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestEmailService_BuiltinFallbackTemplatesAndTimeout(t *testing.T) {
	logger.Init("test")

	t.Run("uses builtin fallback when templates dir is missing in development mode", func(t *testing.T) {
		t.Setenv("ENVIRONMENT", "development")
		origWD, err := os.Getwd()
		if err != nil {
			t.Fatalf("getwd: %v", err)
		}
		tmpDir := t.TempDir()
		if err := os.Chdir(tmpDir); err != nil {
			t.Fatalf("chdir: %v", err)
		}
		defer func() { _ = os.Chdir(origWD) }()

		svc := NewEmailService(&config.EmailConfig{
			TemplatesPath: tmpDir + "/nonexistent",
		})

		if err := svc.SendVerificationEmail("user@example.com", "1234"); err != nil {
			t.Fatalf("expected verification email with builtin fallback to succeed in dev, got %v", err)
		}
		if err := svc.SendPasswordResetEmail("user@example.com", "5678"); err != nil {
			t.Fatalf("expected password reset email with builtin fallback to succeed in dev, got %v", err)
		}
	})

	t.Run("returns clear error instead of hanging when SMTP unconfigured in production", func(t *testing.T) {
		t.Setenv("ENVIRONMENT", "production")
		svc := NewEmailService(&config.EmailConfig{
			TemplatesPath: "/nonexistent/templates",
		})
		err := svc.SendPasswordResetEmail("user@example.com", "5678")
		if err == nil || err.Error() != "SMTP is not configured" {
			t.Fatalf("expected 'SMTP is not configured', got %v", err)
		}
	})

	t.Run("fails quickly on unreachable SMTP host", func(t *testing.T) {
		t.Setenv("ENVIRONMENT", "production")
		svc := NewEmailService(&config.EmailConfig{
			SMTPHost:      "127.0.0.1",
			SMTPPort:      1,
			FromAddress:   "noreply@1kulture.com",
			TemplatesPath: "/nonexistent/templates",
		})
		start := time.Now()
		err := svc.SendVerificationEmail("user@example.com", "1234")
		if err == nil {
			t.Fatalf("expected dial error on unreachable SMTP port")
		}
		if elapsed := time.Since(start); elapsed > 6*time.Second {
			t.Fatalf("expected quick timeout on unreachable SMTP, took %s", elapsed)
		}
	})
}
