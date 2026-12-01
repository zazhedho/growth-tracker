package family

import (
	"github.com/gin-gonic/gin"

	httpfamily "growth-tracker/internal/handlers/http/family"
	httpshared "growth-tracker/internal/handlers/http/shared"
	repositoryfamily "growth-tracker/internal/repositories/family"
	"growth-tracker/internal/router/module"
	servicefamily "growth-tracker/internal/services/family"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := httpfamily.New(servicefamily.NewService(repositoryfamily.NewRepository(d.DB)))
	api := r.Group("").Use(d.Kit.Auth(), httpshared.RequireAccount)
	api.GET("/families", h.ListFamilies)
	api.POST("/families", h.CreateFamily)
	api.POST("/families/:family_id/invitations", h.CreateInvitation)
	api.POST("/family-invitations/accept", h.AcceptInvitation)
	return nil
}
