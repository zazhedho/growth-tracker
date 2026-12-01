package family

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	httpshared "growth-tracker/internal/handlers/http/shared"
)

type Handler struct {
	service Service
}

func New(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListFamilies(c *gin.Context) {
	value, err := h.service.ListFamilies(c.Request.Context(), httpshared.UserID(c))
	httpshared.Respond(c, http.StatusOK, value, err)
}

func (h *Handler) CreateFamily(c *gin.Context) {
	var input dtofamily.CreateInput
	if httpshared.Bind(c, &input) {
		value, err := h.service.CreateFamily(c.Request.Context(), httpshared.UserID(c), input)
		httpshared.Respond(c, http.StatusCreated, value, err)
	}
}

func (h *Handler) CreateInvitation(c *gin.Context) {
	if familyID, ok := httpshared.PathID(c, "family_id"); ok {
		value, err := h.service.CreateInvitation(c.Request.Context(), httpshared.UserID(c), familyID)
		httpshared.Respond(c, http.StatusCreated, value, err)
	}
}

func (h *Handler) AcceptInvitation(c *gin.Context) {
	var input dtofamily.InvitationInput
	if httpshared.Bind(c, &input) {
		value, err := h.service.AcceptInvitation(c.Request.Context(), httpshared.UserID(c), input)
		switch {
		case errors.Is(err, domainfamily.ErrAlreadyMember):
			httpshared.Write(c, http.StatusConflict, domainfamily.ErrAlreadyMember.Error())
		case errors.Is(err, domainfamily.ErrInvitation):
			httpshared.Write(c, http.StatusBadRequest, domainfamily.ErrInvitation.Error())
		default:
			httpshared.Respond(c, http.StatusOK, value, err)
		}
	}
}
