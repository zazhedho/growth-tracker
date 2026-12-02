package immunization

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

const childID = "11111111-1111-1111-1111-111111111111"
const recordID = "22222222-2222-2222-2222-222222222222"
const path = "/children/" + childID + "/immunizations"
const route = "/children/:child_id/immunizations"

type serviceDouble struct {
	actor domainimmunization.Actor
	calls int
	err   error
}

func (s *serviceDouble) List(_ context.Context, actor domainimmunization.Actor, _ string) (dtoimmunization.View, error) {
	s.actor = actor
	s.calls++
	return dtoimmunization.View{}, s.err
}

func (s *serviceDouble) Record(context.Context, string, string, dtoimmunization.RecordInput) ([]dtoimmunization.RecordView, error) {
	s.calls++
	return []dtoimmunization.RecordView{{ID: recordID}}, s.err
}

func (s *serviceDouble) Update(context.Context, string, string, string, dtoimmunization.UpdateInput) (dtoimmunization.RecordView, error) {
	s.calls++
	return dtoimmunization.RecordView{ID: recordID}, s.err
}

func (s *serviceDouble) Delete(context.Context, string, string, string) error {
	s.calls++
	return s.err
}

func TestImmunizationScopeRequiresPermissionAndOptIn(t *testing.T) {
	for _, tc := range []struct {
		query     string
		permitted bool
		wantAll   bool
	}{
		{"?scope=all", true, true}, {"?scope=all", false, false}, {"", true, false},
	} {
		scope := authkit.Scope{UserID: "account"}
		if tc.permitted {
			scope.Permissions = map[string]struct{}{"immunization:list_any": {}}
		}
		svc := &serviceDouble{}
		rec := serve(t, svc, scope, http.MethodGet, path+tc.query, "")
		if rec.Code != http.StatusOK || svc.actor != (domainimmunization.Actor{UserID: "account", CanListAny: tc.wantAll}) {
			t.Errorf("scope %s with permission %v = %d, actor %+v", tc.query, tc.permitted, rec.Code, svc.actor)
		}
	}
}

func TestImmunizationRejectsInvalidScopeJSONAndUUID(t *testing.T) {
	for _, tc := range []struct {
		method, target, body, detail string
		want                         int
	}{
		{http.MethodGet, path + "?scope=mine", "", "periksa kembali data yang diisi", http.StatusBadRequest},
		{http.MethodPost, path, "{", "periksa kembali data yang diisi", http.StatusBadRequest},
		{http.MethodPut, path + "/" + recordID, "{", "periksa kembali data yang diisi", http.StatusBadRequest},
		{http.MethodGet, "/children/bad/immunizations", "", "data tidak ditemukan", http.StatusNotFound},
		{http.MethodDelete, path + "/bad", "", "data tidak ditemukan", http.StatusNotFound},
	} {
		svc := &serviceDouble{}
		rec := serve(t, svc, authkit.Scope{}, tc.method, tc.target, tc.body)
		if rec.Code != tc.want || !strings.Contains(rec.Body.String(), tc.detail) || svc.calls != 0 {
			t.Errorf("%s %s = %d: %s, calls = %d", tc.method, tc.target, rec.Code, rec.Body.String(), svc.calls)
		}
	}
}

func TestImmunizationHandlerMapsDomainErrors(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want int
	}{
		{domainimmunization.ErrNotFound, http.StatusNotFound},
		{domainimmunization.ErrInvalid, http.StatusBadRequest},
	} {
		rec := serve(t, &serviceDouble{err: tc.err}, authkit.Scope{}, http.MethodPost, path, "{}")
		if rec.Code != tc.want || !strings.Contains(rec.Body.String(), tc.err.Error()) {
			t.Errorf("response = %d: %s, want %d with %v", rec.Code, rec.Body.String(), tc.want, tc.err)
		}
	}
}

func TestImmunizationFailureRedactsStorageErrors(t *testing.T) {
	const private = "private immunization note"
	mark := logs.Mark()
	rec := serve(t, &serviceDouble{err: errors.New(private)}, authkit.Scope{}, http.MethodGet, path, "")
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), private) {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	logged := logs.Since(mark)
	if !strings.Contains(logged, "storage operation failed") || strings.Contains(logged, private) {
		t.Fatalf("unexpected log: %s", logged)
	}
}

func serve(t *testing.T, svc *serviceDouble, scope authkit.Scope, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	h := New(svc)
	engine := gin.New()
	engine.GET(route, h.List)
	engine.POST(route, h.Record)
	engine.PUT(route+"/:record_id", h.Update)
	engine.DELETE(route+"/:record_id", h.Delete)
	req := httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}
