package immunization

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/zazhedho/authkit"
	"github.com/zazhedho/gokit"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	all, ok := httpshared.ScopeAll(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	scope := authkit.ScopeFrom(ctx)
	actor := domainimmunization.Actor{UserID: scope.UserID, CanListAny: all && scope.Has("immunization", "list_any")}
	view, err := h.service.List(ctx, actor, childID)
	writeResult(c, "List", http.StatusOK, view, err)
}

func (h *Handler) Record(c *gin.Context) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return
	}
	var input dtoimmunization.RecordInput
	if !bindInput(c, "Record", &input) {
		return
	}
	records, err := h.service.Record(c.Request.Context(), httpshared.UserID(c), childID, input)
	writeResult(c, "Record", http.StatusCreated, records, err)
}

func (h *Handler) Update(c *gin.Context) {
	childID, recordID, ok := recordPath(c)
	if !ok {
		return
	}
	var input dtoimmunization.UpdateInput
	if !bindInput(c, "Update", &input) {
		return
	}
	record, err := h.service.Update(c.Request.Context(), httpshared.UserID(c), childID, recordID, input)
	writeResult(c, "Update", http.StatusOK, record, err)
}

func (h *Handler) Delete(c *gin.Context) {
	childID, recordID, ok := recordPath(c)
	if !ok {
		return
	}
	err := h.service.Delete(c.Request.Context(), httpshared.UserID(c), childID, recordID)
	writeResult(c, "Delete", http.StatusNoContent, nil, err)
}

func recordPath(c *gin.Context) (string, string, bool) {
	childID, ok := httpshared.PathID(c, "child_id")
	if !ok {
		return "", "", false
	}
	recordID, ok := httpshared.PathID(c, "record_id")
	return childID, recordID, ok
}

func bindInput(c *gin.Context, method string, input any) bool {
	decoder := json.NewDecoder(c.Request.Body)
	if decoder.Decode(input) != nil || !errors.Is(decoder.Decode(new(json.RawMessage)), io.EOF) {
		fail(c, method, domainimmunization.ErrInvalid)
		return false
	}
	return true
}

func writeResult(c *gin.Context, method string, status int, value any, err error) {
	switch {
	case err != nil:
		fail(c, method, err)
	case status == http.StatusNoContent:
		c.Status(status)
	default:
		c.JSON(status, gokit.Response(status, http.StatusText(status), gokit.RequestID(c), value))
	}
}

func fail(c *gin.Context, method string, err error) {
	status, detail := immunizationErrorResponse(err)
	if status >= http.StatusInternalServerError {
		err = errors.New("storage operation failed")
	}
	httpshared.Log(c, status, "[ImmunizationHandler]["+method+"]", "Service."+method, err)
	httpshared.Write(c, status, detail)
}

func immunizationErrorResponse(err error) (int, string) {
	switch {
	case errors.Is(err, domainimmunization.ErrNotFound):
		return http.StatusNotFound, domainimmunization.ErrNotFound.Error()
	case errors.Is(err, domainimmunization.ErrInvalid):
		return http.StatusBadRequest, domainimmunization.ErrInvalid.Error()
	default:
		return http.StatusInternalServerError, ""
	}
}
