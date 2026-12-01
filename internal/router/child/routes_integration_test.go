package child

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"gorm.io/gorm"

	domainchild "growth-tracker/internal/domain/child"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

func TestChildRoutesAccess(t *testing.T) {
	const familyID = "11111111-1111-1111-1111-111111111111"
	const path = "/api/families/" + familyID + "/children"
	const input = `{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`
	db := pgtest.Open(t)
	engine := mountChildRoutes(t, db)
	owner := loginChildAccount(t, engine, db, "owner@example.test", "081234567800", "viewer")
	stranger := loginChildAccount(t, engine, db, "stranger@example.test", "081234567801", "viewer")
	admin := loginChildAccount(t, engine, db, "admin@example.test", "081234567802", "admin")

	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO family_members (family_id, user_id, role)
		SELECT ?, id, 'owner' FROM users WHERE email = 'owner@example.test'`, familyID).Error; err != nil {
		t.Fatal(err)
	}
	created := childData[domainchild.Child](t, childRequest(t, engine, owner, http.MethodPost, path, input, http.StatusCreated))
	if created.ID == "" || created.FamilyID != familyID || created.Name != "Rara" {
		t.Fatalf("created child = %+v", created)
	}

	childRequest(t, engine, stranger, http.MethodGet, path, "", http.StatusNotFound)
	childRequest(t, engine, stranger, http.MethodGet, path+"?scope=all", "", http.StatusNotFound)
	childRequest(t, engine, stranger, http.MethodPost, path, input, http.StatusNotFound)

	list := childData[[]domainchild.Child](t, childRequest(t, engine, admin, http.MethodGet, path+"?scope=all", "", http.StatusOK))
	if len(list) != 1 || list[0].ID != created.ID || list[0].FamilyID != familyID {
		t.Fatalf("admin children = %+v", list)
	}
	childRequest(t, engine, admin, http.MethodGet, path, "", http.StatusNotFound)
	childRequest(t, engine, admin, http.MethodPost, path+"?scope=all", input, http.StatusNotFound)
}

func mountChildRoutes(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	d := routertest.NewDeps(t, nil)
	d.DB = db
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: db, AppName: "growth-child-test", JWTKey: "temporary-growth-child-test-signing-key",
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

func loginChildAccount(t *testing.T, engine http.Handler, db *gorm.DB, email, phone, role string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": "Test Parent", "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	childRequest(t, engine, "", http.MethodPost, "/api/user/register", string(body), http.StatusCreated)
	if role == "admin" {
		update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, email)
		if update.Error != nil || update.RowsAffected != 1 {
			t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
		}
	}
	session := childData[struct {
		AccessToken string `json:"access_token"`
	}](t, childRequest(t, engine, "", http.MethodPost, "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func childRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
	}
	return rec
}

func childData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
