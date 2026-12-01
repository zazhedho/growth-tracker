package milestone

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("/children/:child_id/milestones", d.Kit.LoadPermissions(), h.ListMilestones)
	api.PUT("/children/:child_id/milestones/:milestone_id", h.SaveMilestone)
	return nil
}
