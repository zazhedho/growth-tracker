package family

import (
	"time"

	domainfamily "growth-tracker/internal/domain/family"
)

type ListRequest struct {
	Page  int
	Limit int
}

type ListResult struct {
	Items []domainfamily.Family
	Total int64
	Limit int
}

type CreateInput struct {
	Name string `json:"name" binding:"required,max=80"`
}

type Invitation struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type InvitationInput struct {
	Token string `json:"token" binding:"required,max=64"`
}

type Acceptance struct {
	FamilyID string `json:"family_id"`
}
