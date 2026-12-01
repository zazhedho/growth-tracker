package shared

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/gokit"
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
			if !tc.ok {
				assertAccountError(t, rec, http.StatusBadRequest, "periksa kembali data yang diisi")
			}
		})
	}
}

func TestPathIDRejectsInvalidUUID(t *testing.T) {
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Params = gin.Params{{Key: "id", Value: "bad-uuid"}}
	if id, ok := PathID(ctx, "id"); id != "" || ok {
		t.Fatalf("PathID = (%q, %v), want empty ID and false", id, ok)
	}
	assertAccountError(t, rec, http.StatusNotFound, "data tidak ditemukan")
}

func assertAccountError(t *testing.T, rec *httptest.ResponseRecorder, status int, detail string) {
	t.Helper()
	var response gokit.APIResponse
	if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
		len(response.Error) != 1 || response.Error[0].Message != detail {
		t.Fatalf("response = %d: %s, want %d with detail %q", rec.Code, rec.Body.String(), status, detail)
	}
}
