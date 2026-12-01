package settings

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/gokit"
)

type Handler struct {
	timezone string
	sessions bool
}

func New(timezone string, sessions bool) *Handler {
	return &Handler{timezone: timezone, sessions: sessions}
}

func (h *Handler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, gokit.Response(http.StatusOK, "OK", gokit.RequestID(c), gin.H{
		"timezone": h.timezone,
		"sessions": h.sessions,
	}))
}
