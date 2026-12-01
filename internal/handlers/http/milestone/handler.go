package milestone

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainmilestone "growth-tracker/internal/domain/milestone"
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
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	actor := actorFrom(c.Request.Context(), all)
	value, err := h.service.ListMilestones(c.Request.Context(), actor, childID)
	if err != nil {
		fail(c, "ListMilestones", err)
		return
	}
	c.JSON(http.StatusOK, gokit.Response(http.StatusOK, http.StatusText(http.StatusOK), gokit.RequestID(c), value))
}

func (h *Handler) SaveMilestone(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	var input dtomilestone.ObservationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, "SaveMilestone", domainmilestone.ErrInvalid)
		return
	}
	if err := h.service.SaveMilestone(c.Request.Context(), httpshared.UserID(c), childID, c.Param("milestone_id"), input); err != nil {
		fail(c, "SaveMilestone", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func actorFrom(ctx context.Context, all bool) domainmilestone.Actor {
	scope := authkit.ScopeFrom(ctx)
	return domainmilestone.Actor{UserID: scope.UserID, CanListAny: all && scope.Has("milestone", "list_any")}
}

func fail(ctx *gin.Context, method string, err error) {
	status, detail := milestoneErrorResponse(err)
	if status >= http.StatusInternalServerError {
		err = errors.New("storage operation failed")
	}
	httpshared.Log(ctx, status, "[MilestoneHandler]["+method+"]", "Service."+method, err)
	httpshared.Write(ctx, status, detail)
}

func milestoneErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, domainmilestone.ErrNotFound):
		return http.StatusNotFound, domainmilestone.ErrNotFound.Error()
	case errors.Is(err, domainmilestone.ErrInvalid):
		return http.StatusBadRequest, domainmilestone.ErrInvalid.Error()
	default:
		return http.StatusInternalServerError, ""
	}
}
