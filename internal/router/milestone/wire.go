package milestone

import (
	httpmilestone "growth-tracker/internal/handlers/http/milestone"
	repositorymilestone "growth-tracker/internal/repositories/milestone"
	"growth-tracker/internal/router/module"
	servicemilestone "growth-tracker/internal/services/milestone"
)

func wire(d module.Deps, children servicemilestone.ChildFinder) *httpmilestone.Handler {
	repo := repositorymilestone.NewRepository(d.DB)
	return httpmilestone.New(servicemilestone.NewService(repo, children))
}
