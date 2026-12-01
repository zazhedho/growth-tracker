package child

import (
	repositorychild "growth-tracker/internal/repositories/child"
	"growth-tracker/internal/router/module"
	servicechild "growth-tracker/internal/services/child"
)

func Wire(d module.Deps) *servicechild.Service {
	return servicechild.NewService(repositorychild.NewRepository(d.DB))
}
