package child

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dtochild "growth-tracker/internal/dto/child"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListChildren(c *gin.Context) {
	if familyID, ok := httpshared.PathID(c, "family_id"); ok {
		value, err := h.service.ListChildren(c.Request.Context(), httpshared.UserID(c), familyID)
		httpshared.Respond(c, http.StatusOK, value, err)
	}
}

func (h *Handler) CreateChild(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, "family_id")
	var input dtochild.CreateInput
	if ok && httpshared.Bind(c, &input) {
		value, err := h.service.CreateChild(c.Request.Context(), httpshared.UserID(c), familyID, input)
		httpshared.Respond(c, http.StatusCreated, value, err)
	}
}
