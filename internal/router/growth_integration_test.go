package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zazhedho/authkit"

	domainchild "growth-tracker/internal/domain/child"
	domainfamily "growth-tracker/internal/domain/family"
	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtofamily "growth-tracker/internal/dto/family"
	dtomilestone "growth-tracker/internal/dto/milestone"
	"growth-tracker/internal/testutil/pgtest"
	"growth-tracker/internal/testutil/routertest"
)

func TestGrowthSharedFamilyFlow(t *testing.T) {
	d := routertest.NewDeps(t, nil)
	d.DB = pgtest.Open(t)
	var err error
	d.Kit, err = authkit.New(authkit.Config{
		DB: d.DB, AppName: "growth-family-test", JWTKey: "temporary-growth-family-test-signing-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	engine := newEngine(t, d)
	owner := registerParent(t, engine, "Owner Parent", "owner@example.test", "081234567800")
	parent := registerParent(t, engine, "Other Parent", "parent@example.test", "081234567801")
	stranger := registerParent(t, engine, "Other Family", "stranger@example.test", "081234567802")

	family := dataAs[domainfamily.Family](t, growthRequest(t, engine, owner, "POST", "/api/families", `{"name":"Keluarga Uji"}`, http.StatusCreated))
	if family.Role != "owner" || family.ID == "" {
		t.Fatalf("owner family: %+v", family)
	}
	familyPath := "/api/families/" + family.ID
	invite := dataAs[dtofamily.Invitation](t, growthRequest(t, engine, owner, "POST", familyPath+"/invitations", "", http.StatusCreated))
	payload := `{"token":"` + invite.Token + `"}`
	growthRequest(t, engine, parent, "POST", "/api/family-invitations/accept", payload, http.StatusOK)
	growthRequest(t, engine, stranger, "POST", "/api/family-invitations/accept", payload, http.StatusBadRequest)
	growthRequest(t, engine, parent, "POST", familyPath+"/invitations", "", http.StatusNotFound)

	families := dataAs[[]domainfamily.Family](t, growthRequest(t, engine, parent, "GET", "/api/families", "", http.StatusOK))
	if len(families) != 1 || families[0].ID != family.ID || families[0].Role != "member" {
		t.Fatalf("invited parent's families: %+v", families)
	}
	child := dataAs[domainchild.Child](t, growthRequest(t, engine, owner, "POST", familyPath+"/children",
		`{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`, http.StatusCreated))
	growthRequest(t, engine, stranger, "GET", familyPath+"/children", "", http.StatusNotFound)
	growthRequest(t, engine, stranger, "POST", familyPath+"/children", `{"name":"Rara","birth_date":"2024-08-01","sex":"F"}`, http.StatusNotFound)
	children := dataAs[[]domainchild.Child](t, growthRequest(t, engine, parent, "GET", familyPath+"/children", "", http.StatusOK))
	if len(children) != 1 || children[0].ID != child.ID {
		t.Fatalf("shared children: %+v", children)
	}

	childPath := "/api/children/" + child.ID
	measurementPath := childPath + "/measurements"
	created := dataAs[domainmeasurement.Measurement](t, growthRequest(t, engine, owner, "POST", measurementPath,
		`{"measured_on":"2024-08-02","weight_kg":3.15,"head_cm":34}`, http.StatusCreated))
	growthRequest(t, engine, parent, "POST", measurementPath, `{"measured_on":"2024-07-31","weight_kg":3.1}`, http.StatusBadRequest)
	detailsPath := measurementPath + "/" + created.ID
	update := `{"measured_on":"2024-08-02","weight_kg":3.2}`
	growthRequest(t, engine, stranger, "GET", measurementPath, "", http.StatusNotFound)
	growthRequest(t, engine, stranger, "POST", measurementPath, update, http.StatusNotFound)
	growthRequest(t, engine, stranger, "PUT", detailsPath, update, http.StatusNotFound)
	changed := dataAs[domainmeasurement.Measurement](t, growthRequest(t, engine, parent, "PUT", detailsPath, update, http.StatusOK))
	if changed.CreatedBy != created.CreatedBy || changed.UpdatedBy == created.UpdatedBy ||
		changed.WeightKG == nil || *changed.WeightKG != 3.2 || changed.HeadCM != nil {
		t.Fatalf("corrected record: %+v", changed)
	}

	sibling := dataAs[domainchild.Child](t, growthRequest(t, engine, owner, "POST", familyPath+"/children",
		`{"name":"Adik","birth_date":"2024-08-01","sex":"M"}`, http.StatusCreated))
	siblingMeasurement := "/api/children/" + sibling.ID + "/measurements/" + created.ID
	growthRequest(t, engine, parent, "PUT", siblingMeasurement, update, http.StatusNotFound)

	milestonePath := childPath + "/milestones"
	growthRequest(t, engine, stranger, "GET", milestonePath, "", http.StatusNotFound)
	growthRequest(t, engine, stranger, "PUT", milestonePath+"/social-smile", `{"status":"seen"}`, http.StatusNotFound)
	growthRequest(t, engine, parent, "PUT", milestonePath+"/social-smile", `{"status":"seen"}`, http.StatusNoContent)
	items := dataAs[[]dtomilestone.Milestone](t, growthRequest(t, engine, owner, "GET", milestonePath, "", http.StatusOK))
	if len(items) == 0 || items[0].ID != "social-smile" || items[0].Status != "seen" {
		t.Fatalf("shared milestones: %+v", items)
	}
}

func registerParent(t *testing.T, engine http.Handler, name, email, phone string) string {
	t.Helper()
	const password = "SampleFamilyPass42!"
	body, err := json.Marshal(map[string]string{"name": name, "email": email, "phone": phone, "password": password})
	if err != nil {
		t.Fatal(err)
	}
	growthRequest(t, engine, "", "POST", "/api/user/register", string(body), http.StatusCreated)
	session := dataAs[struct {
		AccessToken string `json:"access_token"`
	}](t, growthRequest(t, engine, "", "POST", "/api/user/login",
		`{"email":"`+email+`","password":"`+password+`"}`, http.StatusOK))
	if session.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return session.AccessToken
}

func growthRequest(t *testing.T, engine http.Handler, token, method, path, body string, status int) *httptest.ResponseRecorder {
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

func dataAs[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var response struct{ Data T }
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data
}
