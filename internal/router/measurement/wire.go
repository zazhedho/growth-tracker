package measurement

import (
	httpmeasurement "growth-tracker/internal/handlers/http/measurement"
	repositorymeasurement "growth-tracker/internal/repositories/measurement"
	"growth-tracker/internal/router/module"
	servicemeasurement "growth-tracker/internal/services/measurement"
)

func wire(d module.Deps, children servicemeasurement.ChildFinder) *httpmeasurement.Handler {
	repo := repositorymeasurement.NewRepository(d.DB)
	return httpmeasurement.New(servicemeasurement.NewService(repo, children))
}
