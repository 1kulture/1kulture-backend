package config

import (
	"testing"

	"github.com/spf13/viper"
)

func TestLoadConfig_RenderPortFallbackAndOverride(t *testing.T) {
	setupRequired := func() {
		viper.Reset()
		t.Setenv("ENVIRONMENT", "development")
		t.Setenv("JWT_SECRET", "test-secret-value-at-least-32-chars")
		t.Setenv("JWT_REFRESH_SECRET", "test-refresh-value-at-least-32-chars")
		t.Setenv("DB_PASSWORD", "test-db-password")
		t.Setenv("PAYSTACK_SECRET_KEY", "sk_test_123456")
	}

	t.Run("uses PORT when SERVER_PORT is unset", func(t *testing.T) {
		setupRequired()
		t.Setenv("SERVER_PORT", "")
		t.Setenv("PORT", "10000")
		setDefaults()
		if got := viper.GetString("SERVER_PORT"); got != "10000" {
			t.Fatalf("expected SERVER_PORT default to fall back to PORT 10000, got %q", got)
		}
	})

	t.Run("SERVER_PORT overrides PORT", func(t *testing.T) {
		setupRequired()
		t.Setenv("PORT", "10000")
		t.Setenv("SERVER_PORT", "9090")
		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig failed: %v", err)
		}
		if cfg.Server.Port != "9090" {
			t.Fatalf("expected SERVER_PORT=9090 to win over PORT, got %q", cfg.Server.Port)
		}
	})

	t.Run("RENDER enforces 0.0.0.0 over localhost and binds PORT", func(t *testing.T) {
		setupRequired()
		t.Setenv("RENDER", "true")
		t.Setenv("PORT", "10000")
		t.Setenv("SERVER_PORT", "8080")
		t.Setenv("SERVER_HOST", "127.0.0.1")
		cfg, err := LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig failed: %v", err)
		}
		if cfg.Server.Host != "0.0.0.0" {
			t.Fatalf("expected RENDER=true to normalize loopback host to 0.0.0.0, got %q", cfg.Server.Host)
		}
		if cfg.Server.Port != "10000" {
			t.Fatalf("expected RENDER=true to bind Render PORT 10000, got %q", cfg.Server.Port)
		}
	})
}
