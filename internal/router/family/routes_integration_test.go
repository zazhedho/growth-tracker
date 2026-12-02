package family

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"gorm.io/gorm"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

const (
	invitationSuffix = "/invitations"
	acceptPath       = "/api/family-invitations/accept"
	memberIDKey      = "user_id"
	familiesPath     = "/api/families"
	membersSuffix    = "/members"
	allScope         = "?scope=all"
	ownerName        = "Owner Parent"
	ownerEmail       = "owner@example.test"
	ownerRole        = "owner"
)

func TestFamilyInvitationFlow(t *testing.T) {
	engine := mountFamilyRoutes(t, pgtest.Open(t))
	owner := registerParent(t, engine, ownerName, ownerEmail, "081234567800")
	parent := registerParent(t, engine, "Other Parent", "parent@example.test", "081234567801")
	stranger := registerParent(t, engine, "Other Family", "stranger@example.test", "081234567802")

	family := familyData[domainfamily.Family](t, familyRequest(t, engine, owner, "POST", familiesPath, `{"name":"Keluarga Uji"}`, http.StatusCreated))
	if family.Role != ownerRole || family.ID == "" {
		t.Fatalf("owner family: %+v", family)
	}
	familyPath := familiesPath + "/" + family.ID
	invite := familyData[dtofamily.Invitation](t, familyRequest(t, engine, owner, "POST", familyPath+invitationSuffix, "", http.StatusCreated))
	payload := `{"token":"` + invite.Token + `"}`
	familyRequest(t, engine, parent, "POST", acceptPath, payload, http.StatusOK)
	familyRequest(t, engine, stranger, "POST", acceptPath, payload, http.StatusBadRequest)
	familyRequest(t, engine, parent, "POST", familyPath+invitationSuffix, "", http.StatusNotFound)

	membersPath := familyPath + membersSuffix
	response := familyRequest(t, engine, parent, http.MethodGet, membersPath, "", http.StatusOK)
	members := familyData[[]map[string]string](t, response)
	assertMemberFields(t, members)
	forbidden := familyRequest(t, engine, stranger, http.MethodGet, membersPath+allScope, "", http.StatusNotFound)
	missing := familyRequest(t, engine, parent, http.MethodGet, familiesPath+"/00000000-0000-0000-0000-000000000000"+membersSuffix, "", http.StatusNotFound)
	malformed := familyRequest(t, engine, parent, http.MethodGet, familiesPath+"/invalid"+membersSuffix, "", http.StatusNotFound)
	if detail := familyErrorDetail(t, forbidden); detail != familyErrorDetail(t, missing) || detail != familyErrorDetail(t, malformed) {
		t.Fatal("missing, malformed and forbidden family IDs must return the same detail")
	}

	families := familyData[[]domainfamily.Family](t, familyRequest(t, engine, parent, "GET", familiesPath, "", http.StatusOK))
	if len(families) != 1 || families[0].ID != family.ID || families[0].Role != "member" {
		t.Fatalf("invited parent's families: %+v", families)
	}
	ownerID, memberID := members[0][memberIDKey], members[1][memberIDKey]
	leavePath := membersPath + "/me"
	memberPath := membersPath + "/" + memberID
	for _, token := range []string{parent, stranger} {
		familyRequest(t, engine, token, http.MethodDelete, familyPath, "", http.StatusNotFound)
		familyRequest(t, engine, token, http.MethodDelete, memberPath, "", http.StatusNotFound)
	}
	familyRequest(t, engine, stranger, http.MethodDelete, leavePath, "", http.StatusNotFound)
	familyRequest(t, engine, owner, http.MethodDelete, membersPath+"/invalid", "", http.StatusNotFound)
	familyRequest(t, engine, owner, http.MethodDelete, leavePath, "", http.StatusBadRequest)
	familyRequest(t, engine, owner, http.MethodDelete, membersPath+"/"+ownerID, "", http.StatusBadRequest)
	familyRequest(t, engine, parent, http.MethodDelete, leavePath, "", http.StatusNoContent)
	familyRequest(t, engine, owner, http.MethodDelete, memberPath, "", http.StatusNotFound)
	rejoin := familyData[dtofamily.Invitation](t, familyRequest(t, engine, owner, http.MethodPost, familyPath+invitationSuffix, "", http.StatusCreated))
	familyRequest(t, engine, parent, http.MethodPost, acceptPath, `{"token":"`+rejoin.Token+`"}`, http.StatusOK)
	familyRequest(t, engine, owner, http.MethodDelete, memberPath, "", http.StatusNoContent)
	familyRequest(t, engine, owner, http.MethodDelete, familyPath, "", http.StatusNoContent)
}

func assertMemberFields(t *testing.T, members []map[string]string) {
	t.Helper()
	if len(members) != 2 {
		t.Fatalf("members = %+v, want two", members)
	}
	for i, want := range []struct{ name, email, role string }{
		{ownerName, ownerEmail, ownerRole},
		{"Other Parent", "parent@example.test", "member"},
	} {
		got := members[i]
		if len(got) != 4 || got[memberIDKey] == "" || got["name"] != want.name || got["email"] != want.email || got["role"] != want.role {
			t.Errorf("member %d = %+v", i, got)
		}
	}
}

func familyErrorDetail(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var result struct{ Error []struct{ Message string } }
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Error) != 1 {
		t.Fatalf("expected one error: %s", w.Body.String())
	}
	return result.Error[0].Message
}

func TestFamilyAdminScope(t *testing.T) {
	const adminEmail = "admin@example.test"
	db := pgtest.Open(t)
	engine := mountFamilyRoutes(t, db)
	owner := registerParent(t, engine, ownerName, ownerEmail, "081234567800")
	registerFamilyAccount(t, engine, "Admin Parent", adminEmail, "081234567801")
	update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, adminEmail)
	if update.Error != nil || update.RowsAffected != 1 {
		t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
	}
	admin := loginFamilyAccount(t, engine, adminEmail)
	other := familyData[domainfamily.Family](t, familyRequest(t, engine, owner, http.MethodPost, familiesPath,
		`{"name":"Owner Family"}`, http.StatusCreated))
	own := familyData[domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodPost, familiesPath,
		`{"name":"Admin Family"}`, http.StatusCreated))

	all := familyData[[]domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodGet, familiesPath+allScope, "", http.StatusOK))
	found := false
	for _, item := range all {
		if item.ID == other.ID && item.Name == "Owner Family" {
			found = true
		}
	}
	if len(all) != 2 || !found {
		t.Fatalf("admin families with scope=all = %+v", all)
	}
	mine := familyData[[]domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodGet, familiesPath, "", http.StatusOK))
	if len(mine) != 1 || mine[0].ID != own.ID || mine[0].Role != ownerRole {
		t.Fatalf("admin member-only families = %+v", mine)
	}
	familyRequest(t, engine, admin, http.MethodPost, familiesPath+"/"+other.ID+"/invitations?scope=all", "", http.StatusNotFound)
	membersPath := familiesPath + "/" + other.ID + membersSuffix
	familyRequest(t, engine, admin, http.MethodGet, membersPath, "", http.StatusNotFound)
	members := familyData[[]map[string]string](t, familyRequest(t, engine, admin, http.MethodGet, membersPath+allScope, "", http.StatusOK))
	if len(members) != 1 || members[0]["name"] != ownerName {
		t.Fatalf("admin members with scope=all = %+v", members)
	}
	for _, path := range []string{familiesPath + "/" + other.ID, membersPath + "/me", membersPath + "/" + members[0][memberIDKey]} {
		familyRequest(t, engine, admin, http.MethodDelete, path+allScope, "", http.StatusNotFound)
	}
}

func mountFamilyRoutes(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	d := routertest.NewDeps(t, nil)
	d.DB = db
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: db, AppName: "growth-family-test", JWTKey: "temporary-growth-family-test-signing-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := routertest.Mount(t, Register, d)
	if err := d.Kit.Mount(engine.Group("/api")); err != nil {
		t.Fatal(err)
	}
	return engine
}

const familyAccountPassword = "SampleFamilyPass42!"

func registerParent(t *testing.T, engine http.Handler, name, email, phone string) string {
	t.Helper()
	registerFamilyAccount(t, engine, name, email, phone)
	return loginFamilyAccount(t, engine, email)
}

func registerFamilyAccount(t *testing.T, engine http.Handler, name, email, phone string) {
	t.Helper()
	body, err := json.Marshal(map[string]string{"name": name, "email": email, "phone": phone, "password": familyAccountPassword})
	if err != nil {
		t.Fatal(err)
	}
	familyRequest(t, engine, "", "POST", "/api/user/register", string(body), http.StatusCreated)
}

func loginFamilyAccount(t *testing.T, engine http.Handler, email string) string {
	t.Helper()
	session := familyData[struct {
		AccessToken string `json:"access_token"`
	}](t, familyRequest(t, engine, "", "POST", "/api/user/login",
		`{"email":"`+email+`","password":"`+familyAccountPassword+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func familyRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)
	if w.Code != status {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}

func familyData[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
