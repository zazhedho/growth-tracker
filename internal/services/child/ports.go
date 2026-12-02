package child

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
)

type Repository interface {
	ListChildren(context.Context, domainchild.Actor, string) ([]domainchild.Child, error)
	CreateChild(context.Context, string, domainchild.Child) (domainchild.Child, error)
	CheckMembership(context.Context, string, string) error
	UpdateChild(context.Context, string, domainchild.Child) (domainchild.Child, error)
	DeleteChild(context.Context, string, string) error
}
