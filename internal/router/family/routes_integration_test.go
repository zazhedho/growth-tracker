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

func TestFamilyInvitationFlow(t *testing.T) {
	engine := mountFamilyRoutes(t, pgtest.Open(t))
	owner := registerParent(t, engine, "Owner Parent", "owner@example.test", "081234567800")
	parent := registerParent(t, engine, "Other Parent", "parent@example.test", "081234567801")
	stranger := registerParent(t, engine, "Other Family", "stranger@example.test", "081234567802")

	family := familyData[domainfamily.Family](t, familyRequest(t, engine, owner, "POST", "/api/families", `{"name":"Keluarga Uji"}`, http.StatusCreated))
	if family.Role != "owner" || family.ID == "" {
		t.Fatalf("owner family: %+v", family)
	}
	familyPath := "/api/families/" + family.ID
	invite := familyData[dtofamily.Invitation](t, familyRequest(t, engine, owner, "POST", familyPath+"/invitations", "", http.StatusCreated))
	payload := `{"token":"` + invite.Token + `"}`
	familyRequest(t, engine, parent, "POST", "/api/family-invitations/accept", payload, http.StatusOK)
	familyRequest(t, engine, stranger, "POST", "/api/family-invitations/accept", payload, http.StatusBadRequest)
	familyRequest(t, engine, parent, "POST", familyPath+"/invitations", "", http.StatusNotFound)

	families := familyData[[]domainfamily.Family](t, familyRequest(t, engine, parent, "GET", "/api/families", "", http.StatusOK))
	if len(families) != 1 || families[0].ID != family.ID || families[0].Role != "member" {
		t.Fatalf("invited parent's families: %+v", families)
	}
}

func TestFamilyAdminScope(t *testing.T) {
	const path = "/api/families"
	const adminEmail = "admin@example.test"
	db := pgtest.Open(t)
	engine := mountFamilyRoutes(t, db)
	owner := registerParent(t, engine, "Owner Parent", "owner@example.test", "081234567800")
	registerFamilyAccount(t, engine, "Admin Parent", adminEmail, "081234567801")
	update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, adminEmail)
	if update.Error != nil || update.RowsAffected != 1 {
		t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
	}
	admin := loginFamilyAccount(t, engine, adminEmail)
	other := familyData[domainfamily.Family](t, familyRequest(t, engine, owner, http.MethodPost, path,
		`{"name":"Owner Family"}`, http.StatusCreated))
	own := familyData[domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodPost, path,
		`{"name":"Admin Family"}`, http.StatusCreated))

	all := familyData[[]domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodGet, path+"?scope=all", "", http.StatusOK))
	found := false
	for _, item := range all {
		if item.ID == other.ID && item.Name == "Owner Family" {
			found = true
		}
	}
	if len(all) != 2 || !found {
		t.Fatalf("admin families with scope=all = %+v", all)
	}
	mine := familyData[[]domainfamily.Family](t, familyRequest(t, engine, admin, http.MethodGet, path, "", http.StatusOK))
	if len(mine) != 1 || mine[0].ID != own.ID || mine[0].Role != "owner" {
		t.Fatalf("admin member-only families = %+v", mine)
	}
	familyRequest(t, engine, admin, http.MethodPost, path+"/"+other.ID+"/invitations?scope=all", "", http.StatusNotFound)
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
