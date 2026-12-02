package child

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainchild "growth-tracker/internal/domain/child"
	dtochild "growth-tracker/internal/dto/child"
)

const familyID = "11111111-1111-1111-1111-111111111111"

type serviceDouble struct {
	createCalled bool
	writer       string
	actor        domainchild.Actor
	familyID     string
	result       []domainchild.Child
	err          error
}

func (s *serviceDouble) ListChildren(_ context.Context, actor domainchild.Actor, familyID string) ([]domainchild.Child, error) {
	s.actor, s.familyID = actor, familyID
	return s.result, s.err
}

func (s *serviceDouble) CreateChild(context.Context, string, string, dtochild.CreateInput) (domainchild.Child, error) {
	s.createCalled = true
	return domainchild.Child{}, s.err
}

func TestListChildrenScopesKeepArray(t *testing.T) {
	for _, tc := range []struct {
		name      string
		query     string
		permitted bool
		wantAll   bool
	}{
		{"opted in", "?scope=all&page=ignored&limit=ignored", true, true},
		{"no permission", "?scope=all", false, false},
		{"no opt in", "", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &serviceDouble{result: []domainchild.Child{{ID: "child", FamilyID: familyID}}}
			scope := authkit.Scope{UserID: "account"}
			if tc.permitted {
				scope.Permissions = map[string]struct{}{"child:list_any": {}}
			}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/families/"+familyID+"/children"+tc.query, nil)
			ctx.Params = gin.Params{{Key: "family_id", Value: familyID}}
			New(svc).ListChildren(ctx)

			var response struct {
				CurrentPage json.RawMessage     `json:"current_page"`
				Limit       json.RawMessage     `json:"limit"`
				Total       json.RawMessage     `json:"total_data"`
				Data        []domainchild.Child `json:"data"`
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &response) != nil {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			wantActor := domainchild.Actor{UserID: "account", CanListAny: tc.wantAll}
			assertListChildrenCall(t, svc, wantActor)
			if response.CurrentPage != nil || response.Limit != nil || response.Total != nil ||
				len(response.Data) != 1 || response.Data[0].ID != "child" {
				t.Fatalf("unexpected response: %s", rec.Body.String())
			}
		})
	}
}

func TestListChildrenRejectsInvalidScopeOrFamilyID(t *testing.T) {
	for _, tc := range []struct {
		id, query string
		status    int
		detail    string
	}{
		{familyID, "?scope=ALL", http.StatusBadRequest, "periksa kembali data yang diisi"},
		{"bad-uuid", "", http.StatusNotFound, "data tidak ditemukan"},
	} {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/families/"+tc.id+"/children"+tc.query, nil)
		ctx.Params = gin.Params{{Key: "family_id", Value: tc.id}}
		svc := &serviceDouble{}
		New(svc).ListChildren(ctx)
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.detail) || svc.familyID != "" {
			t.Errorf("id %s query %q = %d: %s, service family %q", tc.id, tc.query, rec.Code, rec.Body.String(), svc.familyID)
		}
	}
}

func TestListChildrenHidesNonMemberFamilyWithoutPermission(t *testing.T) {
	svc := &serviceDouble{err: fmt.Errorf("list: %w", domainchild.ErrNotFound)}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	scope := authkit.Scope{UserID: "non-member"}
	ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/families/"+familyID+"/children?scope=all", nil)
	ctx.Params = gin.Params{{Key: "family_id", Value: familyID}}
	New(svc).ListChildren(ctx)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "data tidak ditemukan") {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	assertListChildrenCall(t, svc, domainchild.Actor{UserID: scope.UserID})
}

func assertListChildrenCall(t *testing.T, svc *serviceDouble, wantActor domainchild.Actor) {
	t.Helper()
	if svc.actor != wantActor || svc.familyID != familyID {
		t.Fatalf("service got %+v, %q", svc.actor, svc.familyID)
	}
}

func TestCreateChildStatus(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{
		{nil, http.StatusCreated},
		{domainchild.ErrNotFound, http.StatusNotFound},
	} {
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		body := strings.NewReader(`{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/families/"+familyID+"/children", body)
		ctx.Params = gin.Params{{Key: "family_id", Value: familyID}}
		New(&serviceDouble{err: tc.err}).CreateChild(ctx)
		if rec.Code != tc.status {
			t.Errorf("CreateChild with %v = %d, want %d: %s", tc.err, rec.Code, tc.status, rec.Body.String())
		}
	}
}

func TestChildFailRedactsStorageErrors(t *testing.T) {
	err := errors.New("private child record value")
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/families/"+familyID+"/children", nil)
	ctx.Params = gin.Params{{Key: "family_id", Value: familyID}}
	mark := logs.Mark()
	New(&serviceDouble{err: err}).ListChildren(ctx)
	logged := logs.Since(mark)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), err.Error()) {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logged, "storage operation failed") || strings.Contains(logged, err.Error()) {
		t.Fatalf("unexpected log: %s", logged)
	}
}

func TestCreateChildRejectsMalformedJSON(t *testing.T) {
	svc := &serviceDouble{}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/families/"+familyID+"/children", strings.NewReader("{"))
	ctx.Request.Header.Set("Content-Type", "application/json")
	ctx.Params = gin.Params{{Key: "family_id", Value: familyID}}
	New(svc).CreateChild(ctx)

	var response gokit.APIResponse
	if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
		len(response.Error) != 1 || response.Error[0].Message != "periksa kembali data yang diisi" {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if svc.createCalled {
		t.Fatal("service called for malformed JSON")
	}
}

func (s *serviceDouble) UpdateChild(_ context.Context, userID, childID string, input dtochild.CreateInput) (domainchild.Child, error) {
	s.writer = userID
	return domainchild.Child{ID: childID, Name: input.Name}, s.err
}

func (s *serviceDouble) DeleteChild(_ context.Context, userID, _ string) error {
	s.writer = userID
	return s.err
}

func TestChildWriteResponses(t *testing.T) {
	const caller = "caller"
	for _, tc := range []struct {
		method string
		id     string
		err    error
		status int
		detail string
	}{
		{http.MethodPut, familyID, nil, http.StatusOK, "Rara"},
		{http.MethodPut, familyID, domainchild.ErrBirthDateConflict, http.StatusBadRequest, domainchild.ErrBirthDateConflict.Error()},
		{http.MethodDelete, familyID, nil, http.StatusNoContent, ""},
		{http.MethodDelete, familyID, domainchild.ErrNotFound, http.StatusNotFound, domainchild.ErrNotFound.Error()},
		{http.MethodPut, "invalid", nil, http.StatusNotFound, domainchild.ErrNotFound.Error()},
	} {
		svc := &serviceDouble{err: tc.err}
		h := New(svc)
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		scope := authkit.Scope{UserID: caller, Permissions: map[string]struct{}{"child:list_any": {}}}
		c.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), tc.method, "/children/"+tc.id+"?scope=all",
			strings.NewReader(`{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`))
		c.Params = gin.Params{{Key: "child_id", Value: tc.id}}
		if tc.method == http.MethodPut {
			h.UpdateChild(c)
		} else {
			h.DeleteChild(c)
		}
		c.Writer.WriteHeaderNow()
		if rec.Code != tc.status || !strings.Contains(rec.Body.String(), tc.detail) {
			t.Fatalf("%s %s = %d: %s", tc.method, tc.id, rec.Code, rec.Body.String())
		}
		wantWriter := ""
		if tc.id == familyID {
			wantWriter = caller
		}
		if svc.writer != wantWriter {
			t.Fatalf("service writer = %q, want %q", svc.writer, wantWriter)
		}
	}
}
