package family

import (
	"context"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
)

type Service interface {
	ListFamilies(ctx context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error)
	ListMembers(ctx context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error)
	CreateFamily(ctx context.Context, userID string, input dtofamily.CreateInput) (domainfamily.Family, error)
	CreateInvitation(ctx context.Context, userID, familyID string) (dtofamily.Invitation, error)
	AcceptInvitation(ctx context.Context, userID string, input dtofamily.InvitationInput) (dtofamily.Acceptance, error)
	DeleteFamily(ctx context.Context, userID, familyID string) error
	RemoveMember(ctx context.Context, userID, familyID, memberID string) error
	LeaveFamily(ctx context.Context, userID, familyID string) error
}
