package child

import (
	httpchild "growth-tracker/internal/handlers/http/child"
	repositorychild "growth-tracker/internal/repositories/child"
	"growth-tracker/internal/router/module"
	servicechild "growth-tracker/internal/services/child"
)

func wire(d module.Deps) *httpchild.Handler {
	repo := repositorychild.NewRepository(d.DB, d.Config.App.Timezone)
	return httpchild.New(servicechild.NewService(repo))
}
