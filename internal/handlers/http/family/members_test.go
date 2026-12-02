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
			svc := &memberServiceDouble{serviceDouble: serviceDouble{err: tc.serviceErr}}
			rec := serveListMembers(t, svc, tc.id, tc.query, tc.permitted)

			if rec.Code != tc.wantStatus || (svc.familyID != "") != tc.called {
				t.Fatalf("response = %d: %s; service family ID = %q", rec.Code, rec.Body.String(), svc.familyID)
			}
			if tc.called && (svc.familyID != familyID || svc.actor != (domainfamily.Actor{UserID: memberAccountID, CanListAny: tc.wantAll})) {
				t.Fatalf("service got %+v and %q", svc.actor, svc.familyID)
			}
			if tc.wantStatus == http.StatusOK {
				assertEmptyMembers(t, rec)
			}
		})
	}
}

const memberAccountID = "account"

func serveListMembers(t *testing.T, svc *memberServiceDouble, id, query string, permitted bool) *httptest.ResponseRecorder {
	t.Helper()
	scope := authkit.Scope{UserID: memberAccountID}
	if permitted {
		scope.Permissions = map[string]struct{}{"family:list_any": {}}
	}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/families/"+id+"/members"+query, nil)
	ctx.Params = gin.Params{{Key: "family_id", Value: id}}
	New(svc).ListMembers(ctx)
	return rec
}

func assertEmptyMembers(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	var result struct{ Data json.RawMessage }
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || string(result.Data) != "[]" {
		t.Fatalf("expected empty members array: %s", rec.Body.String())
	}
}
