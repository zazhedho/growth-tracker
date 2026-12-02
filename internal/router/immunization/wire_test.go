package immunization

import (
	"testing"

	"growth-tracker/internal/testutil/routertest"
)

func TestWireBuildsImmunizationHandler(t *testing.T) {
	if wire(routertest.NewDeps(t, nil)) == nil {
		t.Fatal("wire returned no immunization handler")
	}
}
