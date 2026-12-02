package child

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainchild "growth-tracker/internal/domain/child"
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
	familyID, ok := httpshared.PathID(c, "family_id")
	if !ok {
		return
	}
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	actor := actorFrom(c.Request.Context(), all)
	value, err := h.service.ListChildren(c.Request.Context(), actor, familyID)
	writeResult(c, "ListChildren", http.StatusOK, value, err)
}

func (h *Handler) CreateChild(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, "family_id")
	if !ok {
		return
	}
	var input dtochild.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, "CreateChild", domainchild.ErrInvalid)
		return
	}
	value, err := h.service.CreateChild(c.Request.Context(), httpshared.UserID(c), familyID, input)
	writeResult(c, "CreateChild", http.StatusCreated, value, err)
}

func (h *Handler) UpdateChild(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	var input dtochild.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		input = dtochild.CreateInput{}
	}
	value, err := h.service.UpdateChild(c.Request.Context(), httpshared.UserID(c), childID, input)
	writeResult(c, "UpdateChild", http.StatusOK, value, err)
}

func (h *Handler) DeleteChild(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	if err := h.service.DeleteChild(c.Request.Context(), httpshared.UserID(c), childID); err != nil {
		fail(c, "DeleteChild", err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeResult(c *gin.Context, method string, status int, value any, err error) {
	if err != nil {
		fail(c, method, err)
		return
	}
	c.JSON(status, gokit.Response(status, http.StatusText(status), gokit.RequestID(c), value))
}

func actorFrom(ctx context.Context, all bool) domainchild.Actor {
	scope := authkit.ScopeFrom(ctx)
	return domainchild.Actor{UserID: scope.UserID, CanListAny: all && scope.Has("child", "list_any")}
}

func fail(ctx *gin.Context, method string, err error) {
	status, detail := childErrorResponse(err)
	if status >= http.StatusInternalServerError {
		err = errors.New("storage operation failed")
	}
	httpshared.Log(ctx, status, "[ChildHandler]["+method+"]", "Service."+method, err)
	httpshared.Write(ctx, status, detail)
}

func childErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, domainchild.ErrNotFound):
		return http.StatusNotFound, domainchild.ErrNotFound.Error()
	case errors.Is(err, domainchild.ErrBirthDateConflict):
		return http.StatusBadRequest, domainchild.ErrBirthDateConflict.Error()
	case errors.Is(err, domainchild.ErrInvalid):
		return http.StatusBadRequest, domainchild.ErrInvalid.Error()
	default:
		return http.StatusInternalServerError, ""
	}
}
