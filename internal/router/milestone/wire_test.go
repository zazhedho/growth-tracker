package milestone

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsMilestoneHandler(t *testing.T) {
	if wire(routertest.NewDeps(t, nil)) == nil {
		t.Fatal("wire returned no milestone handler")
	}
}
