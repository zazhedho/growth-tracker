package settings

import (
	"github.com/gin-gonic/gin"

	"growth-tracker/internal/router/module"
)

func Register(r gin.IRouter, d module.Deps) error {
	h := wire(d)
	r.GET("/growth/settings", h.Get)
	return nil
}
