package family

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

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
)

type serviceDouble struct {
	writeCalled bool
	actor       domainfamily.Actor
	req         dtofamily.ListRequest
	result      dtofamily.ListResult
	err         error
}

func (s *serviceDouble) ListFamilies(_ context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error) {
	s.actor, s.req = actor, req
	return s.result, s.err
}

func (s *serviceDouble) CreateFamily(context.Context, string, dtofamily.CreateInput) (domainfamily.Family, error) {
	s.writeCalled = true
	return domainfamily.Family{}, s.err
}

func (s *serviceDouble) CreateInvitation(context.Context, string, string) (dtofamily.Invitation, error) {
	return dtofamily.Invitation{}, s.err
}

func (s *serviceDouble) AcceptInvitation(context.Context, string, dtofamily.InvitationInput) (dtofamily.Acceptance, error) {
	s.writeCalled = true
	return dtofamily.Acceptance{}, s.err
}

func TestListFamiliesScopesPagination(t *testing.T) {
	for _, tc := range []struct {
		name      string
		query     string
		permitted bool
		wantPage  int
		wantLimit int
	}{
		{"opted in", "?scope=all&page=2&limit=5", true, 2, 5},
		{"default limit", "?scope=all", true, 1, 20},
		{"no permission", "?scope=all&page=ignored", false, 0, 0},
		{"no opt in", "?scope=&page=ignored", true, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &serviceDouble{result: dtofamily.ListResult{
				Items: []domainfamily.Family{{ID: "family", Name: "Rumah", Role: "owner"}},
				Total: 42, Limit: tc.wantLimit,
			}}
			scope := authkit.Scope{UserID: "account"}
			if tc.permitted {
				scope.Permissions = map[string]struct{}{"family:list_any": {}}
			}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodGet, "/families"+tc.query, nil)
			New(svc).ListFamilies(ctx)

			var response struct {
				CurrentPage int                   `json:"current_page"`
				Limit       int                   `json:"limit"`
				Total       int                   `json:"total_data"`
				Data        []domainfamily.Family `json:"data"`
			}
			if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &response) != nil {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			wantAll := tc.wantPage != 0
			assertListFamiliesCall(t, svc, wantAll, tc.wantPage, tc.wantLimit)
			if response.CurrentPage != tc.wantPage || response.Limit != tc.wantLimit ||
				len(response.Data) != 1 || response.Data[0].ID != "family" || (wantAll && response.Total != 42) {
				t.Fatalf("unexpected response: %s", rec.Body.String())
			}
		})
	}
}

func assertListFamiliesCall(t *testing.T, svc *serviceDouble, wantAll bool, wantPage, wantLimit int) {
	t.Helper()
	if svc.actor.UserID != "account" || svc.actor.CanListAny != wantAll || svc.req.Page != wantPage || svc.req.Limit != wantLimit {
		t.Fatalf("service got %+v, %+v", svc.actor, svc.req)
	}
}

func TestFamilyErrorResponse(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		detail string
	}{
		{fmt.Errorf("invite: %w", domainfamily.ErrNotFound), http.StatusNotFound, "data tidak ditemukan"},
		{domainfamily.ErrInvalid, http.StatusBadRequest, "periksa kembali data yang diisi"},
		{domainfamily.ErrAlreadyMember, http.StatusConflict, "akun ini sudah tergabung dalam keluarga"},
		{domainfamily.ErrInvitation, http.StatusBadRequest, "undangan sudah dipakai, kedaluwarsa, atau tidak valid"},
	} {
		status, detail := familyErrorResponse(tc.err)
		if status != tc.status || detail != tc.detail {
			t.Errorf("familyErrorResponse(%v) = %d, %q; want %d, %q", tc.err, status, detail, tc.status, tc.detail)
		}
	}
}

func TestCreateInvitationHidesNonMemberFamily(t *testing.T) {
	svc := &serviceDouble{err: domainfamily.ErrNotFound}
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	scope := authkit.Scope{UserID: "non-member"}
	ctx.Request = httptest.NewRequestWithContext(authkit.WithScope(t.Context(), scope), http.MethodPost, "/families/id/invitations?scope=all", nil)
	ctx.Params = gin.Params{{Key: "family_id", Value: "11111111-1111-1111-1111-111111111111"}}
	New(svc).CreateInvitation(ctx)
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "data tidak ditemukan") {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestFamilyFailRedactsStorageErrors(t *testing.T) {
	err := errors.New("private family record value")
	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/families", nil)
	mark := logs.Mark()
	New(&serviceDouble{err: err}).ListFamilies(ctx)
	logged := logs.Since(mark)
	if rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), err.Error()) {
		t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(logged, "storage operation failed") || strings.Contains(logged, err.Error()) {
		t.Fatalf("unexpected log: %s", logged)
	}
}

func TestFamilyWritesRejectMalformedJSON(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		handle     func(*Handler, *gin.Context)
	}{
		{"CreateFamily", "/families", (*Handler).CreateFamily},
		{"AcceptInvitation", "/family-invitations/accept", (*Handler).AcceptInvitation},
	} {
		t.Run(tc.name, func(t *testing.T) {
			svc := &serviceDouble{}
			rec := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(rec)
			ctx.Request = httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader("{"))
			ctx.Request.Header.Set("Content-Type", "application/json")
			tc.handle(New(svc), ctx)

			var response gokit.APIResponse
			if rec.Code != http.StatusBadRequest || json.Unmarshal(rec.Body.Bytes(), &response) != nil ||
				len(response.Error) != 1 || response.Error[0].Message != "periksa kembali data yang diisi" {
				t.Fatalf("response = %d: %s", rec.Code, rec.Body.String())
			}
			if svc.writeCalled {
				t.Fatal("service called for malformed JSON")
			}

		})
	}
}
