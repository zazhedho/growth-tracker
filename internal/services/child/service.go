package child

import (
	"context"
	"strings"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	domainshared "growth-tracker/internal/domain/shared"
	dtochild "growth-tracker/internal/dto/child"
	serviceshared "growth-tracker/internal/services/shared"
)

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListChildren(ctx context.Context, userID, familyID string) ([]domainchild.Child, error) {
	return s.repo.ListChildren(ctx, userID, familyID)
}

func (s *Service) CreateChild(ctx context.Context, userID, familyID string, input dtochild.CreateInput) (domainchild.Child, error) {
	name := strings.TrimSpace(input.Name)
	birthDate, err := time.Parse(time.DateOnly, input.BirthDate)
	if err != nil || !serviceshared.ValidName(name) || birthDate.Year() < 1 || input.BirthDate > time.Now().Format(time.DateOnly) ||
		(input.Sex != "F" && input.Sex != "M") {
		return domainchild.Child{}, domainshared.ErrInvalid
	}
	return s.repo.CreateChild(ctx, userID, domainchild.Child{FamilyID: familyID, Name: name, BirthDate: birthDate, Sex: input.Sex})
}

func (s *Service) FindChild(ctx context.Context, userID, childID string) (domainchild.Child, error) {
	return s.repo.FindChild(ctx, userID, childID)
}
