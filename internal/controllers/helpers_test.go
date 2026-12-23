package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/1kulture/1kulture-backend/internal/utils/logger"
)

func TestHandleDomainError_SanitizesSQLConstraintAndInfraErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger.Init("test")

	cases := []struct {
		name        string
		err         error
		wantStatus  int
		wantTopMsg  string
		wantErrBody string
	}{
		{
			name:        "unique violation sanitized to 409",
			err:         errors.New(`failed to insert interests: ERROR: duplicate key value violates unique constraint "idx_user_interest" (SQLSTATE 23505)`),
			wantStatus:  http.StatusConflict,
			wantTopMsg:  "Resource conflict",
			wantErrBody: "Resource already exists",
		},
		{
			name:       "foreign key violation sanitized to 400",
			err:        errors.New(`failed to create co-organizer: ERROR: insert or update on table "event_co_organizers" violates foreign key constraint "fk_users" (SQLSTATE 23503)`),
			wantStatus: http.StatusBadRequest,
			wantTopMsg: "Referenced resource does not exist",
		},
		{
			name:        "postgres pq error sanitized to 500",
			err:         errors.New(`pq: column "foo" does not exist`),
			wantStatus:  http.StatusInternalServerError,
			wantTopMsg:  "An unexpected error occurred while processing your request",
			wantErrBody: "Internal server error",
		},
		{
			name:        "domain not found maps to 404",
			err:         errors.New("event not found"),
			wantStatus:  http.StatusNotFound,
			wantTopMsg:  "Resource not found",
			wantErrBody: "event not found",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/test", nil)

			handleDomainError(ctx, tc.err)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d (%s)", tc.wantStatus, rec.Code, rec.Body.String())
			}
			var body map[string]interface{}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json: %v", err)
			}
			if body["message"] != tc.wantTopMsg {
				t.Fatalf("expected top message %q, got %v", tc.wantTopMsg, body["message"])
			}
			if tc.wantErrBody != "" {
				errObj, _ := body["error"].(map[string]interface{})
				if errObj["message"] != tc.wantErrBody {
					t.Fatalf("expected error.message %q, got %v", tc.wantErrBody, errObj["message"])
				}
			}
		})
	}
}
