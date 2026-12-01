package shared

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestScopeAll(t *testing.T) {
	for _, tc := range []struct {
		query string
		all   bool
		ok    bool
	}{
		{"", false, true},
		{"?scope=", false, true},
		{"?scope=all", true, true},
		{"?scope=ALL", false, false},
		{"?scope=x", false, false},
	} {
		t.Run("families"+tc.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodGet, "/families"+tc.query, nil)
			if all, ok := ScopeAll(ctx); all != tc.all || ok != tc.ok {
				t.Fatalf("ScopeAll = (%v, %v), want (%v, %v)", all, ok, tc.all, tc.ok)
			}
			if !tc.ok && (rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "periksa kembali data yang diisi")) {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
		})
	}
}
