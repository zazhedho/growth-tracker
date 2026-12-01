package settings

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"growth-tracker/internal/config"
	"growth-tracker/internal/testutil/routertest"
)

func TestWireUsesApplicationTimezone(t *testing.T) {
	d := routertest.NewDeps(t, func(cfg *config.Config) {
		cfg.App.Timezone = "Asia/Makassar"
	})
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	wire(d).Get(ctx)

	var response struct {
		Data struct {
			Timezone string `json:"timezone"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data.Timezone != d.Config.App.Timezone {
		t.Errorf("timezone = %q, want %q", response.Data.Timezone, d.Config.App.Timezone)
	}
}
