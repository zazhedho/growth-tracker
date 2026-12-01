package milestone

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainmilestone "growth-tracker/internal/domain/milestone"
	dtomilestone "growth-tracker/internal/dto/milestone"
)

const childID = "11111111-1111-1111-1111-111111111111"

type serviceDouble struct {
	actor                        domainmilestone.Actor
	userID, childID, milestoneID string
	input                        dtomilestone.ObservationInput
	err                          error
}

func (s *serviceDouble) ListMilestones(_ context.Context, actor domainmilestone.Actor, childID string) ([]dtomilestone.Milestone, error) {
	s.actor, s.childID = actor, childID
	return []dtomilestone.Milestone{{ID: "social-smile"}}, s.err
}

func (s *serviceDouble) SaveMilestone(_ context.Context, userID, childID, milestoneID string, input dtomilestone.ObservationInput) error {
	s.userID, s.childID, s.milestoneID, s.input = userID, childID, milestoneID, input
	return s.err
}

func TestListMilestonesRejectsInvalidScope(t *testing.T) {
	svc := &serviceDouble{}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/children/"+childID+"/milestones?scope=ALL", nil)
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
	New(svc).ListMilestones(ctx)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "periksa kembali data yang diisi") || svc.childID != "" {
		t.Fatalf("response = %d: %s, service child %q", rec.Code, rec.Body.String(), svc.childID)
	}
}

func TestListMilestonesHidesNonMemberChild(t *testing.T) {
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/children/"+childID+"/milestones", nil)
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
	New(&serviceDouble{err: domainmilestone.ErrNotFound}).ListMilestones(ctx)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("ListMilestones = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestListMilestonesScopesKeepArray(t *testing.T) {
	for _, tc := range []struct {
		name, query        string
		permitted, wantAll bool
	}{
		{"opted in", "?scope=all&page=ignored&limit=ignored", true, true},
		{"no permission", "?scope=all", false, false},
		{"no opt in", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &serviceDouble{}
			scope := authkit.Scope{UserID: "account"}
			if tc.permitted {
				scope.Permissions = map[string]struct{}{"milestone:list_any": {}}
			}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/children/"+childID+"/milestones"+tc.query, nil)
			ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
			New(svc).ListMilestones(ctx)

			var response struct {
				CurrentPage json.RawMessage          `json:"current_page"`
				Limit       json.RawMessage          `json:"limit"`
				Total       json.RawMessage          `json:"total_data"`
				Data        []dtomilestone.Milestone `json:"data"`
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
				response.CurrentPage != nil || response.Limit != nil || response.Total != nil ||
				len(response.Data) != 1 || response.Data[0].ID != "social-smile" {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if svc.actor != (domainmilestone.Actor{UserID: scope.UserID, CanListAny: tc.wantAll}) || svc.childID != childID {
				t.Fatalf("service got %+v, %q", svc.actor, svc.childID)
			}
		})
	}
}

func TestSaveMilestoneStatus(t *testing.T) {
	const milestoneID = "social-smile"
	for _, tc := range []struct {
		name, input, detail string
		err                 error
		status              int
	}{
		{"saved", "seen", "", nil, http.StatusNoContent},
		{"invalid status", "unknown", "periksa kembali data yang diisi", nil, http.StatusBadRequest},
		{"not found", "seen", "data tidak ditemukan", domainmilestone.ErrNotFound, http.StatusNotFound},
		{"invalid from service", "seen", "periksa kembali data yang diisi", domainmilestone.ErrInvalid, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := authkit.Scope{UserID: "admin", Permissions: map[string]struct{}{"milestone:list_any": {}}}
			rec := httptest.NewRecorder()
			path := "/children/" + childID + "/milestones/" + milestoneID
			body := strings.NewReader(`{"status":"` + tc.input + `"}`)
			req := httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodPut, path+"?scope=all", body)
			svc := &serviceDouble{err: tc.err}
			engine := gin.New()
			engine.PUT("/children/:child_id/milestones/:milestone_id", New(svc).SaveMilestone)
			engine.ServeHTTP(rec, req)
			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.detail) {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if tc.status == http.StatusNoContent && rec.Body.Len() != 0 {
				t.Fatalf("unexpected response body: %s", rec.Body.String())
			}
			assertSaveMilestoneCall(t, svc, scope.UserID, milestoneID, tc.input)
		})
	}
}

func assertSaveMilestoneCall(t *testing.T, svc *serviceDouble, userID, milestoneID, status string) {
	t.Helper()
	if status == "unknown" {
		if svc.userID != "" {
			t.Fatalf("unexpected service call for user %q", svc.userID)
		}
	} else if svc.userID != userID || svc.childID != childID || svc.milestoneID != milestoneID || svc.input.Status != status {
		t.Fatalf("service got %q, %q, %q, %+v", svc.userID, svc.childID, svc.milestoneID, svc.input)
	}
}

func TestMilestoneFailRedactsStorageErrors(t *testing.T) {
	err := errors.New("private milestone value")
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/children/"+childID+"/milestones", nil)
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}}
	mark := logs.Mark()
	New(&serviceDouble{err: err}).ListMilestones(ctx)
	logged := logs.Since(mark)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), err.Error()) {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logged, "storage operation failed") || strings.Contains(logged, err.Error()) {
		t.Fatalf("unexpected log: %s", logged)
	}
}

func TestSaveMilestoneRejectsMalformedJSON(t *testing.T) {
	svc := &serviceDouble{}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodPut, "/children/"+childID+"/milestones/social-smile", strings.NewReader("{"))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "child_id", Value: childID}, {Key: "milestone_id", Value: "social-smile"}}
	New(svc).SaveMilestone(ctx)

	var response gokit.APIResponse
	if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
		len(response.Error) != 1 || response.Error[0].Message != "periksa kembali data yang diisi" {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.childID != "" {
		t.Fatal("service called for malformed JSON")
	}
}
