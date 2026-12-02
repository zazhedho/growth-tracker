package family

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

const (
	defaultListLimit = 20
	familyIDParam    = "family_id"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListFamilies(c *gin.Context) {
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	actor := actorFrom(c.Request.Context(), all)
	var req dtofamily.ListRequest
	if actor.CanListAny {
		params, err := gokit.GetBaseParams(c.Request.URL.Query(), "", "", defaultListLimit)
		if err != nil {
			fail(c, "ListFamilies", domainfamily.ErrInvalid)
			return
		}
		req = dtofamily.ListRequest{Page: params.Page, Limit: params.Limit}
	}
	result, err := h.service.ListFamilies(c.Request.Context(), actor, req)
	if err != nil {
		fail(c, "ListFamilies", err)
		return
	}
	logID := gokit.RequestID(c)
	if actor.CanListAny {
		c.JSON(http.StatusOK, gokit.PaginationResponse(http.StatusOK, result.Total, req.Page, result.Limit, logID, result.Items))
		return
	}
	c.JSON(http.StatusOK, gokit.Response(http.StatusOK, http.StatusText(http.StatusOK), logID, result.Items))
}

func (h *Handler) ListMembers(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, familyIDParam)
	if !ok {
		return
	}
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	actor := actorFrom(c.Request.Context(), all)
	members, err := h.service.ListMembers(c.Request.Context(), actor, familyID)
	writeResult(c, "ListMembers", http.StatusOK, members, err)
}

func (h *Handler) CreateFamily(c *gin.Context) {
	var input dtofamily.CreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, "CreateFamily", domainfamily.ErrInvalid)
		return
	}
	value, err := h.service.CreateFamily(c.Request.Context(), httpshared.UserID(c), input)
	writeResult(c, "CreateFamily", http.StatusCreated, value, err)
}

func (h *Handler) CreateInvitation(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, familyIDParam)
	if !ok {
		return
	}
	value, err := h.service.CreateInvitation(c.Request.Context(), httpshared.UserID(c), familyID)
	writeResult(c, "CreateInvitation", http.StatusCreated, value, err)
}

func (h *Handler) AcceptInvitation(c *gin.Context) {
	var input dtofamily.InvitationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fail(c, "AcceptInvitation", domainfamily.ErrInvalid)
		return
	}
	value, err := h.service.AcceptInvitation(c.Request.Context(), httpshared.UserID(c), input)
	writeResult(c, "AcceptInvitation", http.StatusOK, value, err)
}

func (h *Handler) DeleteFamily(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, familyIDParam)
	if ok {
		writeDeletion(c, "DeleteFamily", h.service.DeleteFamily(c.Request.Context(), httpshared.UserID(c), familyID))
	}
}

func (h *Handler) RemoveMember(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, familyIDParam)
	if !ok {
		return
	}
	memberID, ok := httpshared.PathID(c, "user_id")
	if ok {
		writeDeletion(c, "RemoveMember", h.service.RemoveMember(c.Request.Context(), httpshared.UserID(c), familyID, memberID))
	}
}

func (h *Handler) LeaveFamily(c *gin.Context) {
	familyID, ok := httpshared.PathID(c, familyIDParam)
	if ok {
		writeDeletion(c, "LeaveFamily", h.service.LeaveFamily(c.Request.Context(), httpshared.UserID(c), familyID))
	}
}

func writeDeletion(c *gin.Context, method string, err error) {
	if err != nil {
		fail(c, method, err)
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

func actorFrom(ctx context.Context, all bool) domainfamily.Actor {
	scope := authkit.ScopeFrom(ctx)
	return domainfamily.Actor{UserID: scope.UserID, CanListAny: all && scope.Has("family", "list_any")}
}

func fail(ctx *gin.Context, method string, err error) {
	status, detail := familyErrorResponse(err)
	if status >= http.StatusInternalServerError {
		err = errors.New("storage operation failed")
	}
	httpshared.Log(ctx, status, "[FamilyHandler]["+method+"]", "Service."+method, err)
	httpshared.Write(ctx, status, detail)
}

func familyErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, domainfamily.ErrNotFound):
		return http.StatusNotFound, domainfamily.ErrNotFound.Error()
	case errors.Is(err, domainfamily.ErrInvalid):
		return http.StatusBadRequest, domainfamily.ErrInvalid.Error()
	case errors.Is(err, domainfamily.ErrAlreadyMember):
		return http.StatusConflict, domainfamily.ErrAlreadyMember.Error()
	case errors.Is(err, domainfamily.ErrOwnerRemoval):
		return http.StatusBadRequest, domainfamily.ErrOwnerRemoval.Error()
	case errors.Is(err, domainfamily.ErrOwnerLeave):
		return http.StatusBadRequest, domainfamily.ErrOwnerLeave.Error()
	case errors.Is(err, domainfamily.ErrInvitation):
		return http.StatusBadRequest, domainfamily.ErrInvitation.Error()
	default:
		return http.StatusInternalServerError, ""
	}
}
