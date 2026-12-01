package child

import (
	"github.com/gin-gonic/gin"

	httpchild "growth-tracker/internal/handlers/http/child"
	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Bind(children httpchild.Service) module.Registrar {
	h := httpchild.New(children)
	return func(r gin.IRouter, d module.Deps) error {
		api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
		api.GET("/families/:family_id/children", h.ListChildren)
		api.POST("/families/:family_id/children", h.CreateChild)
		return nil
	}
}
