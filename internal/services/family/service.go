package family

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	serviceshared "growth-tracker/internal/services/shared"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListFamilies(ctx context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error) {
	return s.repo.ListFamilies(ctx, actor, req)
}

func (s *Service) ListMembers(ctx context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error) {
	return s.repo.ListMembers(ctx, actor, familyID)
}

func (s *Service) CreateFamily(ctx context.Context, userID string, input dtofamily.CreateInput) (domainfamily.Family, error) {
	name := strings.TrimSpace(input.Name)
	if !serviceshared.ValidName(name) {
		return domainfamily.Family{}, domainfamily.ErrInvalid
	}
	return s.repo.CreateFamily(ctx, userID, name)
}

func (s *Service) CreateInvitation(ctx context.Context, userID, familyID string) (dtofamily.Invitation, error) {
	invite := dtofamily.Invitation{Token: rand.Text(), ExpiresAt: time.Now().UTC().Add(72 * time.Hour)}
	err := s.repo.CreateInvitation(ctx, userID, familyID, tokenHash(invite.Token), invite.ExpiresAt)
	return invite, err
}

func (s *Service) AcceptInvitation(ctx context.Context, userID string, input dtofamily.InvitationInput) (dtofamily.Acceptance, error) {
	token := strings.TrimSpace(input.Token)
	if len(token) < 26 || len(token) > 64 {
		return dtofamily.Acceptance{}, domainfamily.ErrInvitation
	}
	familyID, err := s.repo.AcceptInvitation(ctx, userID, tokenHash(token))
	return dtofamily.Acceptance{FamilyID: familyID}, err
}

func tokenHash(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *Service) DeleteFamily(ctx context.Context, userID, familyID string) error {
	return s.repo.DeleteFamily(ctx, userID, familyID)
}

func (s *Service) RemoveMember(ctx context.Context, userID, familyID, memberID string) error {
	return s.repo.RemoveMember(ctx, userID, familyID, memberID)
}

func (s *Service) LeaveFamily(ctx context.Context, userID, familyID string) error {
	return s.repo.LeaveFamily(ctx, userID, familyID)
}
