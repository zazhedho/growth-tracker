package child

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsChildHandler(t *testing.T) {
	if handler := wire(routertest.NewDeps(t, nil)); handler == nil {
		t.Fatal("wire returned no child handler")
	}
}
