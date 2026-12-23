package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/1kulture/1kulture-backend/internal/utils/jwt"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestAuthMiddleware_AcceptsBearerAndBareSwaggerJWT(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init("test")

	jwtMgr := jwt.NewJWTManager("access-secret", "refresh-secret", "1kulture", "1kulture-web", time.Hour, 24*time.Hour)
	uid := uuid.New()
	tokens, err := jwtMgr.GenerateTokens(uid, "guest@example.com", []string{"guest"})
	if err != nil {
		t.Fatalf("GenerateTokens failed: %v", err)
	}

	router := gin.New()
	router.PUT("/protected", AuthMiddleware(jwtMgr), func(c *gin.Context) {
		got, _ := c.Get("user_id")
		if got != uid {
			t.Fatalf("expected user_id %s, got %v", uid, got)
		}
		c.Status(http.StatusOK)
	})
	router.GET("/optional", OptionalAuthMiddleware(jwtMgr), func(c *gin.Context) {
		got, exists := c.Get("user_id")
		if exists && got != uid {
			t.Fatalf("expected user_id %s, got %v", uid, got)
		}
		c.Status(http.StatusOK)
	})

	cases := []struct {
		name       string
		header     string
		wantStatus int
	}{
		{"standard Bearer token", "Bearer " + tokens.AccessToken, http.StatusOK},
		{"lowercase bearer token", "bearer " + tokens.AccessToken, http.StatusOK},
		{"bare JWT copied from Swagger", tokens.AccessToken, http.StatusOK},
		{"missing header", "", http.StatusUnauthorized},
		{"malformed header", "Token abc", http.StatusUnauthorized},
		{"refresh token rejected as access token", tokens.RefreshToken, http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/protected", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected %d, got %d (%s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}

	// OptionalAuthMiddleware handles bare JWT and anonymous cleanly.
	reqOpt := httptest.NewRequest(http.MethodGet, "/optional", nil)
	reqOpt.Header.Set("Authorization", tokens.AccessToken)
	recOpt := httptest.NewRecorder()
	router.ServeHTTP(recOpt, reqOpt)
	if recOpt.Code != http.StatusOK {
		t.Fatalf("expected optional bare JWT 200, got %d", recOpt.Code)
	}
}
