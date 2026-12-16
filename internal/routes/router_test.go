package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/config"
	"github.com/1kulture/1kulture-backend/internal/utils/jwt"
	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestSetupRouter_RegistersAllRoutesAndSwaggerParity(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init("test")

	cfg := &config.Config{
		App: config.AppConfig{
			Version: "1.0.0-test",
		},
		Security: config.SecurityConfig{
			AllowedOrigins: []string{"*"},
		},
	}
	jwtMgr := jwt.NewJWTManager("access-secret", "refresh-secret", "1kulture", "1kulture-users", time.Hour, 24*time.Hour)

	router := SetupRouter(cfg, nil, nil, jwtMgr, nil)
	if router == nil {
		t.Fatal("SetupRouter returned nil")
	}

	// Health endpoint works
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected GET /health 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// Ready handles nil db cleanly with 503 instead of panicking
	reqReady := httptest.NewRequest(http.MethodGet, "/ready", nil)
	recReady := httptest.NewRecorder()
	router.ServeHTTP(recReady, reqReady)
	if recReady.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected GET /ready 503 when db nil, got %d", recReady.Code)
	}

	// Verify 100% route parity between /api/v1 routes in Gin and docs/swagger.json
	rawSwagger, err := os.ReadFile("../../docs/swagger.json")
	if err != nil {
		t.Fatalf("failed to read docs/swagger.json: %v", err)
	}
	var spec struct {
		BasePath string                            `json:"basePath"`
		Paths    map[string]map[string]interface{} `json:"paths"`
	}
	if err := json.Unmarshal(rawSwagger, &spec); err != nil {
		t.Fatalf("failed to parse docs/swagger.json: %v", err)
	}

	paramRe := regexp.MustCompile(`\{([^}]+)\}`)
	swaggerSet := make(map[string]bool)
	for path, methods := range spec.Paths {
		ginPath := "/api/v1" + paramRe.ReplaceAllString(path, `:$1`)
		for m := range methods {
			switch m {
			case "get", "post", "put", "patch", "delete":
				swaggerSet[httpMethodUpper(m)+" "+ginPath] = true
			}
		}
	}

	ginSet := make(map[string]bool)
	for _, r := range router.Routes() {
		if len(r.Path) >= 7 && r.Path[:7] == "/api/v1" {
			key := r.Method + " " + r.Path
			ginSet[key] = true
			if !swaggerSet[key] {
				t.Errorf("router route %s is missing from docs/swagger.json", key)
			}
		}
	}
	for k := range swaggerSet {
		if !ginSet[k] {
			t.Errorf("swagger route %s does not exist in router", k)
		}
	}
}

func httpMethodUpper(m string) string {
	switch m {
	case "get":
		return http.MethodGet
	case "post":
		return http.MethodPost
	case "put":
		return http.MethodPut
	case "patch":
		return http.MethodPatch
	case "delete":
		return http.MethodDelete
	default:
		return m
	}
}
