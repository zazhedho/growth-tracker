package immunization

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	api := r.Group("/children/:child_id/immunizations").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("", d.Kit.LoadPermissions(), h.List)
	api.POST("", h.Record)
	api.PUT("/:record_id", h.Update)
	api.DELETE("/:record_id", h.Delete)
	return nil
}
