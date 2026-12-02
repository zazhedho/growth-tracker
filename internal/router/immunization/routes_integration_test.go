package immunization

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"gorm.io/gorm"

	dtoimmunization "growth-tracker/internal/dto/immunization"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

const seededChild = "22222222-2222-2222-2222-222222222222"
const immunizationPath = "/api/children/" + seededChild + "/immunizations"
const hbInput = `{"given_on":"2024-08-01","vaccine_code":"hb","dose_number":0}`
const correction = `{"given_on":"2024-08-02","place":"klinik"}`

func TestImmunizationReadAnyScopeNeverAllowsWrites(t *testing.T) {
	db := pgtest.Open(t)
	engine := mountImmunizationRoutes(t, db)
	owner := loginImmunizationAccount(t, engine, db, "owner@example.test", "081234567800", "viewer")
	stranger := loginImmunizationAccount(t, engine, db, "stranger@example.test", "081234567801", "viewer")
	admin := loginImmunizationAccount(t, engine, db, "admin@example.test", "081234567802", "admin")
	seedImmunizationChild(t, db)
	recordPath := immunizationPath + "/" + createImmunizationRecord(t, engine, owner).ID

	immunizationRequest(t, engine, stranger, http.MethodGet, immunizationPath+"?scope=all", "", http.StatusNotFound)
	immunizationRequest(t, engine, admin, http.MethodGet, immunizationPath, "", http.StatusNotFound)
	immunizationRequest(t, engine, admin, http.MethodGet, immunizationPath+"?scope=all", "", http.StatusOK)
	immunizationRequest(t, engine, admin, http.MethodPost, immunizationPath+"?scope=all", hbInput, http.StatusNotFound)
	immunizationRequest(t, engine, admin, http.MethodPut, recordPath+"?scope=all", correction, http.StatusNotFound)
	immunizationRequest(t, engine, admin, http.MethodDelete, recordPath+"?scope=all", "", http.StatusNotFound)

	response := immunizationRequest(t, engine, owner, http.MethodPut, recordPath, correction, http.StatusOK)
	changed := immunizationData[dtoimmunization.RecordView](t, response)
	if changed.GivenOn != "2024-08-02" || changed.Place == nil || *changed.Place != "klinik" {
		t.Fatalf("updated record = %+v", changed)
	}
	immunizationRequest(t, engine, owner, http.MethodDelete, recordPath, "", http.StatusNoContent)
	immunizationRequest(t, engine, owner, http.MethodDelete, recordPath, "", http.StatusNotFound)
}

func TestImmunizationCombinationUsesSeededCatalog(t *testing.T) {
	db := pgtest.Open(t)
	engine := mountImmunizationRoutes(t, db)
	owner := loginImmunizationAccount(t, engine, db, "owner@example.test", "081234567800", "viewer")
	seedImmunizationChild(t, db)
	createImmunizationRecord(t, engine, owner)
	const combo = `{"given_on":"2024-09-30","combination_code":"pentavalen"}`
	response := immunizationRequest(t, engine, owner, http.MethodPost, immunizationPath, combo, http.StatusCreated)
	records := immunizationData[[]dtoimmunization.RecordView](t, response)
	if len(records) != 3 {
		t.Fatalf("combination records = %+v, want DTP, HB and Hib", records)
	}
	for i, code := range []string{"dtp", "hb", "hib"} {
		if records[i].VaccineCode != code || records[i].DoseNumber != 1 {
			t.Errorf("combination record = %+v, want %s dose 1", records[i], code)
		}
	}
	response = immunizationRequest(t, engine, owner, http.MethodGet, immunizationPath, "", http.StatusOK)
	view := immunizationData[dtoimmunization.View](t, response)
	if view.Schedule.Year != 2027 || len(view.Combinations) != 3 || len(view.Bands) == 0 {
		t.Fatalf("schedule = %+v, combinations = %d, bands = %d", view.Schedule, len(view.Combinations), len(view.Bands))
	}
}

func seedImmunizationChild(t *testing.T, db *gorm.DB) {
	t.Helper()
	for _, query := range []string{
		"INSERT INTO families (id, name) VALUES (?, 'Family')",
		"INSERT INTO family_members (family_id, user_id, role) SELECT ?, id, 'owner' FROM users WHERE email = 'owner@example.test'",
		"INSERT INTO children (family_id, id, name, birth_date, sex) VALUES (?, '" + seededChild + "', 'Rara', '2024-08-01', 'F')",
	} {
		if err := db.Exec(query, seededChild).Error; err != nil {
			t.Fatal(err)
		}
	}
}

func createImmunizationRecord(t *testing.T, engine http.Handler, owner string) dtoimmunization.RecordView {
	t.Helper()
	response := immunizationRequest(t, engine, owner, http.MethodPost, immunizationPath, hbInput, http.StatusCreated)
	created := immunizationData[[]dtoimmunization.RecordView](t, response)
	if len(created) != 1 || created[0].ID == "" || created[0].ChildID != seededChild {
		t.Fatalf("created record = %+v", created)
	}
	return created[0]
}

func mountImmunizationRoutes(t *testing.T, db *gorm.DB) *gin.Engine {
	t.Helper()
	d := routertest.NewDeps(t, nil)
	d.DB = db
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: db, AppName: "growth-immunization-test", JWTKey: "temporary-growth-immunization-test-signing-key",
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

func loginImmunizationAccount(t *testing.T, engine http.Handler, db *gorm.DB, email, phone, role string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": "Test Parent", "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	immunizationRequest(t, engine, "", http.MethodPost, "/api/user/register", string(body), http.StatusCreated)
	if role == "admin" {
		update := db.Exec(`UPDATE users SET role = roles.name, role_id = roles.id
		FROM roles WHERE roles.name = 'admin' AND roles.deleted_at IS NULL AND users.email = ?`, email)
		if update.Error != nil || update.RowsAffected != 1 {
			t.Fatalf("assign admin role: updated %d rows, error %v", update.RowsAffected, update.Error)
		}
	}
	session := immunizationData[struct {
		AccessToken string `json:"access_token"`
	}](t, immunizationRequest(t, engine, "", http.MethodPost, "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func immunizationRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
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

func immunizationData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
