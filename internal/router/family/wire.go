package family

import (
	httpfamily "growth-tracker/internal/handlers/http/family"
	repositoryfamily "growth-tracker/internal/repositories/family"
	"growth-tracker/internal/router/module"
	servicefamily "growth-tracker/internal/services/family"
)

func wire(d module.Deps) *httpfamily.Handler {
	repo := repositoryfamily.NewRepository(d.DB)
	svc := servicefamily.NewService(repo)
	return httpfamily.New(svc)
}
