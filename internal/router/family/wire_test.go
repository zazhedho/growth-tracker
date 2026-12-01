package family

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsFamilyHandler(t *testing.T) {
	if handler := wire(routertest.NewDeps(t, nil)); handler == nil {
		t.Fatal("wire returned no family handler")
	}
}
