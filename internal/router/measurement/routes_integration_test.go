package measurement

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"gorm.io/gorm"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

func TestMeasurementRoutesAccessAndValidation(t *testing.T) {
	const (
		familyID    = "11111111-1111-1111-1111-111111111111"
		childID     = "22222222-2222-2222-2222-222222222222"
		siblingID   = "33333333-3333-3333-3333-333333333333"
		path        = "/api/children/" + childID + "/measurements"
		siblingPath = "/api/children/" + siblingID + "/measurements"
		input       = `{"measured_on":"2024-08-02","weight_kg":3.15}`
		correction  = `{"measured_on":"2024-08-02","weight_kg":3.2}`
	)
	db := pgtest.Open(t)
	engine := mountMeasurementRoutes(t, db)
	owner := loginMeasurementAccount(t, engine, db, "owner@example.test", "081234567800", "viewer")
	stranger := loginMeasurementAccount(t, engine, db, "stranger@example.test", "081234567801", "viewer")
	admin := loginMeasurementAccount(t, engine, db, "admin@example.test", "081234567802", "admin")

	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO family_members (family_id, user_id, role)
		SELECT ?, id, 'owner' FROM users WHERE email = 'owner@example.test'`, familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO children (id, family_id, name, birth_date, sex)
		VALUES (?, ?, 'Rara', '2024-08-01', 'F'), (?, ?, 'Adik', '2024-08-01', 'M')`, childID, familyID, siblingID, familyID).Error; err != nil {
		t.Fatal(err)
	}

	measurementRequest(t, engine, owner, http.MethodPost, path, `{"measured_on":"2024-07-31","weight_kg":3.15}`, http.StatusBadRequest)
	created := measurementData[domainmeasurement.Measurement](t, measurementRequest(t, engine, owner, http.MethodPost, path, input, http.StatusCreated))
	if created.ID == "" || created.ChildID != childID {
		t.Fatalf("created measurement = %+v", created)
	}
	recordPath := path + "/" + created.ID
	measurementRequest(t, engine, owner, http.MethodPut, siblingPath+"/"+created.ID, correction, http.StatusNotFound)

	measurementRequest(t, engine, stranger, http.MethodGet, path, "", http.StatusNotFound)
	measurementRequest(t, engine, stranger, http.MethodGet, path+"?scope=all", "", http.StatusNotFound)
	measurementRequest(t, engine, stranger, http.MethodPost, path, input, http.StatusNotFound)
	measurementRequest(t, engine, stranger, http.MethodPut, recordPath, correction, http.StatusNotFound)

	measurementRequest(t, engine, admin, http.MethodGet, path, "", http.StatusNotFound)
	measurementRequest(t, engine, admin, http.MethodPost, path+"?scope=all", input, http.StatusNotFound)
	measurementRequest(t, engine, admin, http.MethodPut, recordPath+"?scope=all", correction, http.StatusNotFound)
	list := measurementData[[]domainmeasurement.Measurement](t, measurementRequest(t, engine, admin, http.MethodGet, path+"?scope=all", "", http.StatusOK))
	if len(list) != 1 || list[0].ID != created.ID || list[0].ChildID != childID ||
		list[0].WeightKG == nil || *list[0].WeightKG != 3.15 {
		t.Fatalf("admin measurements = %+v", list)
	}
}

func mountMeasurementRoutes(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	d := routertest.NewDeps(t, nil)
	d.DB = db
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: db, AppName: "growth-measurement-test", JWTKey: "temporary-growth-measurement-test-signing-key",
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

func loginMeasurementAccount(t *testing.T, engine http.Handler, db *gorm.DB, email, phone, role string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": "Test Parent", "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	measurementRequest(t, engine, "", http.MethodPost, "/api/user/register", string(body), http.StatusCreated)
	if role == "admin" {
		update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, email)
		if update.Error != nil || update.RowsAffected != 1 {
			t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
		}
	}
	session := measurementData[struct {
		AccessToken string `json:"access_token"`
	}](t, measurementRequest(t, engine, "", http.MethodPost, "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func measurementRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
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

func measurementData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
