package settings

import (
	"net/http"
	"slices"
	"testing"

	"growth-tracker/internal/router/module"
	"growth-tracker/internal/testutil/routertest"
)

func TestSettingsRouteIsPublic(t *testing.T) {
	engine := routertest.Mount(t, Register, module.Deps{})
	want := []string{"GET /api/growth/settings"}
	if got := routertest.SortedKeys(routertest.RouteSet(engine)); !slices.Equal(got, want) {
		t.Fatalf("routes = %v, want %v", got, want)
	}
	if got := routertest.Serve(engine, http.MethodGet, "/api/growth/settings"); got != http.StatusOK {
		t.Errorf("settings without token = %d, want 200", got)
	}
}
