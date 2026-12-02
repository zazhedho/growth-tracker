package family

import (
	"github.com/gin-gonic/gin"

	httpshared "growth-tracker/internal/handlers/http/shared"
	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("/families", d.Kit.LoadPermissions(), h.ListFamilies)
	api.GET("/families/:family_id/members", d.Kit.LoadPermissions(), h.ListMembers)
	api.POST("/families", h.CreateFamily)
	api.POST("/families/:family_id/invitations", h.CreateInvitation)
	api.POST("/family-invitations/accept", h.AcceptInvitation)
	return nil
}
