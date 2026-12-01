package measurement

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
	servicemeasurement "growth-tracker/internal/services/measurement"
)

func Bind(children servicemeasurement.ChildFinder) module.Registrar {
	return func(r gin.IRouter, d module.Deps) error {
		h := wire(d, children)
		api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
		api.GET("/children/:child_id/measurements", h.ListMeasurements)
		api.POST("/children/:child_id/measurements", h.SaveMeasurement)
		api.PUT("/children/:child_id/measurements/:measurement_id", h.SaveMeasurement)
		return nil
	}
}
