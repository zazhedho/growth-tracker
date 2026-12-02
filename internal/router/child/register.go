package child

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("/families/:family_id/children", d.Kit.LoadPermissions(), h.ListChildren)
	api.POST("/families/:family_id/children", h.CreateChild)
	api.PUT("/children/:child_id", h.UpdateChild)
	api.DELETE("/children/:child_id", h.DeleteChild)
	return nil
}
