package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"growth-tracker/internal/config"
	"growth-tracker/internal/testutil/routertest"
)

func TestGrowthEndpointsRequireAuthentication(t *testing.T) {
	engine := newEngine(t, routertest.NewDeps(t, nil))
	family := "/api/families/01900000-0000-7000-8000-000000000001"
	child := "/api/children/01900000-0000-7000-8000-000000000002"
	for _, route := range []struct{ method, path string }{
		{"GET", "/api/families"},
		{"POST", "/api/families"},
		{"POST", family + "/invitations"},
		{"POST", "/api/family-invitations/accept"},
		{"GET", family + "/children"},
		{"POST", family + "/children"},
		{"GET", child + "/measurements"},
		{"POST", child + "/measurements"},
		{"PUT", child + "/measurements/01900000-0000-7000-8000-000000000003"},
		{"GET", child + "/milestones"},
		{"PUT", child + "/milestones/social-smile"},
	} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(route.method, route.path, nil))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s = %d, want 401", route.method, route.path, w.Code)
		}
	}
}

func TestGrowthSettings(t *testing.T) {
	engine := newEngine(t, routertest.NewDeps(t, func(cfg *config.Config) {
		cfg.App.Timezone = "Asia/Makassar"
	}))
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest("GET", "/api/growth/settings", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("settings = %d, want 200", w.Code)
	}
	var response struct {
		Data struct {
			Timezone string `json:"timezone"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Data.Timezone != "Asia/Makassar" {
		t.Errorf("timezone = %q, want the application time zone", response.Data.Timezone)
	}
}

func TestFeatureModulesOwnTheirRoutes(t *testing.T) {
	d := routertest.NewDeps(t, nil)
	owners, _ := routeOwners(t, d, modules(d))
	want := map[string]string{
		"GET /api/families":                                        "family",
		"POST /api/families":                                       "family",
		"POST /api/families/:family_id/invitations":                "family",
		"POST /api/family-invitations/accept":                      "family",
		"GET /api/families/:family_id/children":                    "child",
		"POST /api/families/:family_id/children":                   "child",
		"GET /api/children/:child_id/measurements":                 "measurement",
		"POST /api/children/:child_id/measurements":                "measurement",
		"PUT /api/children/:child_id/measurements/:measurement_id": "measurement",
		"GET /api/children/:child_id/milestones":                   "milestone",
		"PUT /api/children/:child_id/milestones/:milestone_id":     "milestone",
	}
	for route, module := range want {
		if owner := owners[route]; owner != module {
			t.Errorf("%s owned by %q, want %q", route, owner, module)
		}
	}
}
