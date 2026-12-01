package milestone

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"gorm.io/gorm"

	dtomilestone "growth-tracker/internal/dto/milestone"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

func TestMilestoneRoutesAccessAndUpdate(t *testing.T) {
	const (
		familyID    = "11111111-1111-1111-1111-111111111111"
		childID     = "22222222-2222-2222-2222-222222222222"
		path        = "/api/children/" + childID + "/milestones"
		milestoneID = "social-smile"
		recordPath  = path + "/" + milestoneID
	)
	db := pgtest.Open(t)
	engine := mountMilestoneRoutes(t, db)
	owner := loginMilestoneAccount(t, engine, db, "owner@example.test", "081234567800", "viewer")
	stranger := loginMilestoneAccount(t, engine, db, "stranger@example.test", "081234567801", "viewer")
	admin := loginMilestoneAccount(t, engine, db, "admin@example.test", "081234567802", "admin")

	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO family_members (family_id, user_id, role)
		SELECT ?, id, 'owner' FROM users WHERE email = 'owner@example.test'`, familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO children (id, family_id, name, birth_date, sex)
		VALUES (?, ?, 'Rara', '2024-08-01', 'F')`, childID, familyID).Error; err != nil {
		t.Fatal(err)
	}

	milestoneRequest(t, engine, owner, http.MethodPut, recordPath, `{"status":"seen"}`, http.StatusNoContent)
	assertMilestoneStatus(t, milestoneRequest(t, engine, owner, http.MethodGet, path, "", http.StatusOK), milestoneID, "seen")

	milestoneRequest(t, engine, stranger, http.MethodGet, path, "", http.StatusNotFound)
	milestoneRequest(t, engine, stranger, http.MethodGet, path+"?scope=all", "", http.StatusNotFound)
	milestoneRequest(t, engine, stranger, http.MethodPut, recordPath, `{"status":"not_seen"}`, http.StatusNotFound)

	milestoneRequest(t, engine, admin, http.MethodGet, path, "", http.StatusNotFound)
	milestoneRequest(t, engine, admin, http.MethodPut, recordPath+"?scope=all", `{"status":"not_seen"}`, http.StatusNotFound)
	assertMilestoneStatus(t, milestoneRequest(t, engine, admin, http.MethodGet, path+"?scope=all", "", http.StatusOK), milestoneID, "seen")
}

func assertMilestoneStatus(t *testing.T, rec *httptest.ResponseRecorder, id, status string) {
	t.Helper()
	list := milestoneData[[]dtomilestone.Milestone](t, rec)
	for _, item := range list {
		if item.ID == id {
			if item.Status != status {
				t.Fatalf("milestone %q status = %q, want %q", id, item.Status, status)
			}
			return
		}
	}
	t.Fatalf("milestone %q missing from %+v", id, list)
}

func mountMilestoneRoutes(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	d := routertest.NewDeps(t, nil)
	d.DB = db
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: db, AppName: "growth-milestone-test", JWTKey: "temporary-growth-milestone-test-signing-key",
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

func loginMilestoneAccount(t *testing.T, engine http.Handler, db *gorm.DB, email, phone, role string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": "Test Parent", "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	milestoneRequest(t, engine, "", http.MethodPost, "/api/user/register", string(body), http.StatusCreated)
	if role == "admin" {
		update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, email)
		if update.Error != nil || update.RowsAffected != 1 {
			t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
		}
	}
	session := milestoneData[struct {
		AccessToken string `json:"access_token"`
	}](t, milestoneRequest(t, engine, "", http.MethodPost, "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func milestoneRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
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

func milestoneData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
