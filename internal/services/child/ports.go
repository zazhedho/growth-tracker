package child

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
)

type Repository interface {
	ListChildren(context.Context, domainchild.Actor, string) ([]domainchild.Child, error)
	CreateChild(context.Context, string, domainchild.Child) (domainchild.Child, error)
	FindChild(context.Context, string, string) (domainchild.Child, error)
}
