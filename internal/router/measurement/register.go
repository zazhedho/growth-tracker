package measurement

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("/children/:child_id/measurements", d.Kit.LoadPermissions(), h.ListMeasurements)
	api.POST("/children/:child_id/measurements", h.SaveMeasurement)
	api.PUT("/children/:child_id/measurements/:measurement_id", h.SaveMeasurement)
	return nil
}
