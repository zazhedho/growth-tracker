package milestone

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dtomilestone "growth-tracker/internal/dto/milestone"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListMilestones(c *gin.Context) {
	if childID, ok := httpshared.PathID(c, "child_id"); ok {
		value, err := h.service.ListMilestones(c.Request.Context(), httpshared.UserID(c), childID)
		httpshared.Respond(c, http.StatusOK, value, err)
	}
}

func (h *Handler) SaveMilestone(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	var input dtomilestone.ObservationInput
	if ok && httpshared.Bind(c, &input) {
		err := h.service.SaveMilestone(c.Request.Context(), httpshared.UserID(c), childID, c.Param("milestone_id"), input)
		httpshared.Respond(c, http.StatusNoContent, nil, err)
	}
}
