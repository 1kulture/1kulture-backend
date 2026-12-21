package main

import (
	"testing"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestInitRedis_OptionalWhenEmptyOrUnreachable(t *testing.T) {
	logger.Init("test")

	t.Run("skips cleanly when host is empty", func(t *testing.T) {
		app := &Application{config: &config.Config{}}
		if err := app.initRedis(); err != nil {
			t.Fatalf("expected nil error when REDIS_HOST empty, got %v", err)
		}
		if app.redis != nil {
			t.Fatalf("expected app.redis to remain nil when skipped")
		}
	})

	t.Run("leaves app.redis nil when unreachable", func(t *testing.T) {
		app := &Application{
			config: &config.Config{
				Redis: config.RedisConfig{
					Host: "127.0.0.1",
					Port: "1",
				},
			},
		}
		if err := app.initRedis(); err == nil {
			t.Fatalf("expected connection error on unreachable port")
		}
		if app.redis != nil {
			t.Fatalf("expected app.redis to stay nil on failed ping so /ready stays healthy")
		}
	})
}
