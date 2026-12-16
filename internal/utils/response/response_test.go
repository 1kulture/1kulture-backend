package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPaginated_PreventsZeroAndNegativeDivisionPanics(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cases := []struct {
		name      string
		page      int
		perPage   int
		total     int64
		wantPage  int
		wantPer   int
		wantPages int
	}{
		{"zero per_page", 1, 0, 15, 1, 20, 1},
		{"negative page and per_page", -2, -10, 45, 1, 20, 3},
		{"zero total", 2, 10, 0, 2, 10, 0},
		{"normal second page", 2, 10, 25, 2, 10, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Set("request_id", "req-test")

			Paginated(c, "ok", []string{"a"}, tc.page, tc.perPage, tc.total)

			if rec.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d", rec.Code)
			}

			var body Response
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid json response: %v", err)
			}
			if !body.Success || body.Meta == nil {
				t.Fatalf("expected success with meta, got %+v", body)
			}
			if body.Meta.Page != tc.wantPage || body.Meta.PerPage != tc.wantPer || body.Meta.TotalPages != tc.wantPages {
				t.Fatalf("got meta %+v, want page=%d perPage=%d totalPages=%d", body.Meta, tc.wantPage, tc.wantPer, tc.wantPages)
			}
		})
	}
}
