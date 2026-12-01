package child

import (
	httpchild "growth-tracker/internal/handlers/http/child"
	repositorychild "growth-tracker/internal/repositories/child"
	"growth-tracker/internal/router/module"
	servicechild "growth-tracker/internal/services/child"
)

func wire(d module.Deps) *httpchild.Handler {
	return httpchild.New(Wire(d))
}

func Wire(d module.Deps) *servicechild.Service {
	return servicechild.NewService(repositorychild.NewRepository(d.DB))
}
