package milestone

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
	servicemilestone "growth-tracker/internal/services/milestone"
)

func Bind(children servicemilestone.ChildFinder) module.Registrar {
	return func(r gin.IRouter, d module.Deps) error {
		h := wire(d, children)
		api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
		api.GET("/children/:child_id/milestones", h.ListMilestones)
		api.PUT("/children/:child_id/milestones/:milestone_id", h.SaveMilestone)
		return nil
	}
}
