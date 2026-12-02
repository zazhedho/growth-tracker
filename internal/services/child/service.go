package child

import (
	"context"
	"strings"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	dtochild "growth-tracker/internal/dto/child"
	serviceshared "growth-tracker/internal/services/shared"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListChildren(ctx context.Context, actor domainchild.Actor, familyID string) ([]domainchild.Child, error) {
	return s.repo.ListChildren(ctx, actor, familyID)
}

func (s *Service) CreateChild(ctx context.Context, userID, familyID string, input dtochild.CreateInput) (domainchild.Child, error) {
	child, err := childFromInput(input)
	if err != nil {
		return domainchild.Child{}, err
	}
	child.FamilyID = familyID
	return s.repo.CreateChild(ctx, userID, child)
}

func (s *Service) UpdateChild(ctx context.Context, userID, childID string, input dtochild.CreateInput) (domainchild.Child, error) {
	child, err := childFromInput(input)
	if err != nil {
		if accessErr := s.repo.CheckMembership(ctx, userID, childID); accessErr != nil {
			return domainchild.Child{}, accessErr
		}
		return domainchild.Child{}, err
	}
	child.ID = childID
	return s.repo.UpdateChild(ctx, userID, child)
}

func (s *Service) DeleteChild(ctx context.Context, userID, childID string) error {
	return s.repo.DeleteChild(ctx, userID, childID)
}

func childFromInput(input dtochild.CreateInput) (domainchild.Child, error) {
	name := strings.TrimSpace(input.Name)
	birthDate, err := time.Parse(time.DateOnly, input.BirthDate)
	if err != nil || !serviceshared.ValidName(name) || birthDate.Year() < 1 || input.BirthDate > time.Now().Format(time.DateOnly) ||
		(input.Sex != "F" && input.Sex != "M") {
		return domainchild.Child{}, domainchild.ErrInvalid
	}
	return domainchild.Child{Name: name, BirthDate: birthDate, Sex: input.Sex}, nil
}
