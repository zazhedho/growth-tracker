package family

import (
	"context"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
)

type Service interface {
	ListFamilies(context.Context, string) ([]domainfamily.Family, error)
	CreateFamily(context.Context, string, dtofamily.CreateInput) (domainfamily.Family, error)
	CreateInvitation(context.Context, string, string) (dtofamily.Invitation, error)
	AcceptInvitation(context.Context, string, dtofamily.InvitationInput) (dtofamily.Acceptance, error)
}
