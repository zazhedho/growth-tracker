package child

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsChildHandler(t *testing.T) {
	if wire(routertest.NewDeps(t, nil)) == nil {
		t.Fatal("wire returned no child handler")
	}
}
