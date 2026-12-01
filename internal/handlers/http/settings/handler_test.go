package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetReturnsTimezoneAndSessionSupport(t *testing.T) {
	for _, sessions := range []bool{true, false} {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		New("Asia/Makassar", sessions).Get(ctx)

		if rec.Code != http.StatusOK {
			t.Fatalf("settings = %d, want 200", rec.Code)
		}
		var response struct {
			Data struct {
				Timezone string `json:"timezone"`
				Sessions bool   `json:"sessions"`
			} `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.Data.Timezone != "Asia/Makassar" || response.Data.Sessions != sessions {
			t.Errorf("settings data = %+v, want timezone Asia/Makassar and sessions %v", response.Data, sessions)
		}
	}
}
