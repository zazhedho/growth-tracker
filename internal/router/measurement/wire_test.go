package measurement

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsMeasurementHandler(t *testing.T) {
	if handler := wire(routertest.NewDeps(t, nil)); handler == nil {
		t.Fatal("wire returned no measurement handler")
	}
}
