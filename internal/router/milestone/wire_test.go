package milestone

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsMilestoneHandler(t *testing.T) {
	if handler := wire(routertest.NewDeps(t, nil)); handler == nil {
		t.Fatal("wire returned no milestone handler")
	}
}
