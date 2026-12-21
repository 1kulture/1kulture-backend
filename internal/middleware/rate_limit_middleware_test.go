package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/config"
)

func TestRateLimitMiddleware_InMemoryFallbackWithoutRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.POST("/auth/signin", RateLimitMiddleware(nil, config.RateLimitConfig{
		Requests: 2,
		Duration: 50 * time.Millisecond,
	}), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/signin", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	reqBlocked := httptest.NewRequest(http.MethodPost, "/auth/signin", nil)
	recBlocked := httptest.NewRecorder()
	r.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 3rd request to be rate-limited (429), got %d", recBlocked.Code)
	}

	time.Sleep(60 * time.Millisecond)

	reqAfterWindow := httptest.NewRequest(http.MethodPost, "/auth/signin", nil)
	recAfterWindow := httptest.NewRecorder()
	r.ServeHTTP(recAfterWindow, reqAfterWindow)
	if recAfterWindow.Code != http.StatusOK {
		t.Fatalf("expected request after window reset to pass (200), got %d", recAfterWindow.Code)
	}
}
