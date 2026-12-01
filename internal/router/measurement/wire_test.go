package measurement

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsMeasurementHandler(t *testing.T) {
	if wire(routertest.NewDeps(t, nil)) == nil {
		t.Fatal("wire returned no measurement handler")
	}
}
