package measurement

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainmeasurement "growth-tracker/internal/domain/measurement"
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
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	actor := actorFrom(c.Request.Context(), all)
	value, err := h.service.ListMeasurements(c.Request.Context(), actor, childID)
	writeResult(c, "ListMeasurements", http.StatusOK, value, err)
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
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, "SaveMeasurement", domainmeasurement.ErrInvalid)
		return
	}
	value, err := h.service.SaveMeasurement(c.Request.Context(), httpshared.UserID(c), childID, measurementID, input)
	writeResult(c, "SaveMeasurement", status, value, err)
}

func writeResult(c *gin.Context, method string, status int, value any, err error) {
	if err != nil {
		fail(c, method, err)
		return
	}
	c.JSON(status, gokit.Response(status, http.StatusText(status), gokit.RequestID(c), value))
}

func actorFrom(ctx context.Context, all bool) domainmeasurement.Actor {
	scope := authkit.ScopeFrom(ctx)
	return domainmeasurement.Actor{UserID: scope.UserID, CanListAny: all && scope.Has("measurement", "list_any")}
}

func fail(ctx *gin.Context, method string, err error) {
	status, detail := measurementErrorResponse(err)
	if status >= http.StatusInternalServerError {
		err = errors.New("storage operation failed")
	}
	httpshared.Log(ctx, status, "[MeasurementHandler]["+method+"]", "Service."+method, err)
	httpshared.Write(ctx, status, detail)
}

func measurementErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, domainmeasurement.ErrNotFound):
		return http.StatusNotFound, domainmeasurement.ErrNotFound.Error()
	case errors.Is(err, domainmeasurement.ErrInvalid):
		return http.StatusBadRequest, domainmeasurement.ErrInvalid.Error()
	default:
		return http.StatusInternalServerError, ""
	}
}
