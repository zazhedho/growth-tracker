package settings

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetReturnsTimezone(t *testing.T) {
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	New("Asia/Makassar").Get(ctx)

	if rec.Code != http.StatusOK {
		t.Fatalf("settings = %d, want 200", rec.Code)
	}
	var response struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Data) != 1 || response.Data["timezone"] != "Asia/Makassar" {
		t.Errorf("settings data = %v, want only timezone Asia/Makassar", response.Data)
	}
}
