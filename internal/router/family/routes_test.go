package family

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"

	"growth-tracker/internal/testutil/routertest"
)

func TestFamilyRoutesAndProtection(t *testing.T) {
	gin.SetMode(gin.TestMode)
	d := routertest.NewDeps(t, nil)
	db, mock := routertest.NewExecDB(t)
	const key = "test-jwt-key-that-is-at-least-32-characters-long"
	var err error
	d.Kit, err = authkit.New(authkit.Config{DB: db, AppName: "growth-tracker-test", JWTKey: key})
	if err != nil {
		t.Fatal(err)
	}
	d.DB = db
	engine := routertest.Mount(t, Register, d)
	want := []string{
		"DELETE /api/families/:family_id",
		"DELETE /api/families/:family_id/members/:user_id",
		"DELETE /api/families/:family_id/members/me",
		"GET /api/families",
		"GET /api/families/:family_id/members",
		"POST /api/families",
		"POST /api/families/:family_id/invitations",
		"POST /api/family-invitations/accept",
	}
	if got := routertest.SortedKeys(routertest.RouteSet(engine)); !slices.Equal(got, want) {
		t.Fatalf("routes = %v, want %v", got, want)
	}
	const userID = "11111111-1111-1111-1111-111111111111"
	familyPath := familiesPath + "/" + userID
	for _, route := range []struct{ method, path string }{
		{http.MethodDelete, familyPath},
		{http.MethodDelete, familyPath + membersSuffix + "/" + userID},
		{http.MethodDelete, familyPath + membersSuffix + "/me"},
		{http.MethodGet, familiesPath},
		{http.MethodGet, "/api/families/" + userID + "/members"},
		{http.MethodPost, "/api/families"},
		{http.MethodPost, "/api/families/" + userID + "/invitations"},
		{http.MethodPost, "/api/family-invitations/accept"},
	} {
		if got := routertest.Serve(engine, route.method, route.path); got != http.StatusUnauthorized {
			t.Errorf("%s %s without token = %d, want 401", route.method, route.path, got)
		}
	}

	token, err := d.Kit.IssueAccessToken(userID, "", "viewer")
	if err != nil {
		t.Fatal(err)
	}
	mock.ExpectQuery(`FROM "blacklist"`).WillReturnRows(sqlmock.NewRows([]string{"?column?"}))
	mock.ExpectQuery(`FROM "users"`).WillReturnRows(sqlmock.NewRows([]string{"role", "tokens_valid_after"}).AddRow("viewer", nil))
	mock.ExpectQuery(`FROM "users"`).WillReturnRows(sqlmock.NewRows([]string{"id"}))
	req := httptest.NewRequest(http.MethodGet, "/api/families?scope=all", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 from permission lookup for a missing user, got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
