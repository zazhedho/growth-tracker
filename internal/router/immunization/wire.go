package immunization

import (
	httpimmunization "growth-tracker/internal/handlers/http/immunization"
	repositoryimmunization "growth-tracker/internal/repositories/immunization"
	"growth-tracker/internal/router/module"
	serviceimmunization "growth-tracker/internal/services/immunization"
)

func wire(d module.Deps) *httpimmunization.Handler {
	repo := repositoryimmunization.NewRepository(d.DB)
	return httpimmunization.New(serviceimmunization.NewService(repo, repo))
}
