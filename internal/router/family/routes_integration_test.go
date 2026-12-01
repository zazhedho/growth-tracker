package family

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

func TestFamilyInvitationFlow(t *testing.T) {
	d := routertest.NewDeps(t, nil)
	d.DB = pgtest.Open(t)
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: d.DB, AppName: "growth-family-test", JWTKey: "temporary-growth-family-test-signing-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := gin.New()
	api := engine.Group("/api")
	if err := d.Kit.Mount(api); err != nil {
		t.Fatal(err)
	}
	if err := Register(api, d); err != nil {
		t.Fatal(err)
	}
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

func registerParent(t *testing.T, engine http.Handler, name, email, phone string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": name, "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	familyRequest(t, engine, "", "POST", "/api/user/register", string(body), http.StatusCreated)
	session := familyData[struct {
		AccessToken string `json:"access_token"`
	}](t, familyRequest(t, engine, "", "POST", "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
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
