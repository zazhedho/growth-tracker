package family

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsFamilyHandler(t *testing.T) {
	if wire(routertest.NewDeps(t, nil)) == nil {
		t.Fatal("wire returned no family handler")
	}
}
