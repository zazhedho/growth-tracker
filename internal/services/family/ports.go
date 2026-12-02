package family

import (
	"context"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
)

type Repository interface {
	ListFamilies(ctx context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error)
	ListMembers(ctx context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error)
	CreateFamily(ctx context.Context, userID, name string) (domainfamily.Family, error)
	CreateInvitation(ctx context.Context, userID, familyID, tokenHash string, expires time.Time) error
	AcceptInvitation(ctx context.Context, userID, tokenHash string) (string, error)
	DeleteFamily(ctx context.Context, userID, familyID string) error
	RemoveMember(ctx context.Context, userID, familyID, memberID string) error
	LeaveFamily(ctx context.Context, userID, familyID string) error
}
