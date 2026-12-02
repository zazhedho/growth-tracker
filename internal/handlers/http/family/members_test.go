package family

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"

	domainfamily "growth-tracker/internal/domain/family"
)

func (s *serviceDouble) ListMembers(context.Context, domainfamily.Actor, string) ([]domainfamily.Member, error) {
	return nil, s.err
}

type memberServiceDouble struct {
	serviceDouble
	familyID string
}

func (s *memberServiceDouble) ListMembers(_ context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error) {
	s.actor, s.familyID = actor, familyID
	return []domainfamily.Member{}, s.err
}

func TestListMembersScopeAndErrors(t *testing.T) {
	const familyID = "11111111-1111-1111-1111-111111111111"
	const all = "?scope=all"
	for _, tc := range []struct {
		name, id, query string
		permitted       bool
		wantAll         bool
		serviceErr      error
		wantStatus      int
		called          bool
	}{
		{"member", familyID, all, false, false, nil, http.StatusOK, true},
		{"admin default", familyID, "", true, false, domainfamily.ErrNotFound, http.StatusNotFound, true},
		{"admin all", familyID, all, true, true, nil, http.StatusOK, true},
		{"malformed ID", "invalid", all, true, false, nil, http.StatusNotFound, false},
		{"invalid scope", familyID, "?scope=invalid", true, false, nil, http.StatusBadRequest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const accountID = "account"
			scope := authkit.Scope{UserID: accountID}
			if tc.permitted {
				scope.Permissions = map[string]struct{}{"family:list_any": {}}
			}
			svc := &memberServiceDouble{serviceDouble: serviceDouble{err: tc.serviceErr}}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/families/"+tc.id+"/members"+tc.query, nil)
			ctx.Params = gin.Params{{Key: "family_id", Value: tc.id}}
			New(svc).ListMembers(ctx)

			if rec.Code != tc.wantStatus || (svc.familyID != "") != tc.called {
				t.Fatalf("response = %d: %s; service family ID = %q", rec.Code, rec.Body.String(), svc.familyID)
			}
			if tc.called && (svc.familyID != familyID || svc.actor != (domainfamily.Actor{UserID: accountID, CanListAny: tc.wantAll})) {
				t.Fatalf("service got %+v and %q", svc.actor, svc.familyID)
			}
			if tc.wantStatus == http.StatusOK {
				assertEmptyMembers(t, rec)
			}
		})
	}
}

func assertEmptyMembers(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	var result struct{ Data json.RawMessage }
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || string(result.Data) != "[]" {
		t.Fatalf("expected empty members array: %s", rec.Body.String())
	}
}
