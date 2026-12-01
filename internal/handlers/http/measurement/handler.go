package measurement

import (
	"net/http"

	"github.com/gin-gonic/gin"

	dtomeasurement "growth-tracker/internal/dto/measurement"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListMeasurements(c *gin.Context) {
	if childID, ok := httpshared.PathID(c, "child_id"); ok {
		value, err := h.service.ListMeasurements(c.Request.Context(), httpshared.UserID(c), childID)
		httpshared.Respond(c, http.StatusOK, value, err)
	}
}

func (h *Handler) SaveMeasurement(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	status := http.StatusCreated
	var measurementID string
	if c.Request.Method == http.MethodPut {
		measurementID, ok = httpshared.PathID(c, "measurement_id")
		if !ok {
			return
		}
		status = http.StatusOK
	}
	var input dtomeasurement.SaveInput
	if httpshared.Bind(c, &input) {
		value, err := h.service.SaveMeasurement(c.Request.Context(), httpshared.UserID(c), childID, measurementID, input)
		httpshared.Respond(c, status, value, err)
	}
}
