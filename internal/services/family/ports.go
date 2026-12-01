package family

import (
	"context"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
)

type Repository interface {
	ListFamilies(context.Context, string) ([]domainfamily.Family, error)
	CreateFamily(context.Context, string, string) (domainfamily.Family, error)
	CreateInvitation(context.Context, string, string, string, time.Time) error
	AcceptInvitation(context.Context, string, string) (string, error)
}
