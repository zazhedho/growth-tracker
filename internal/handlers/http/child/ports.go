package child

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
	dtochild "growth-tracker/internal/dto/child"
)

type Service interface {
	ListChildren(context.Context, domainchild.Actor, string) ([]domainchild.Child, error)
	CreateChild(context.Context, string, string, dtochild.CreateInput) (domainchild.Child, error)
	UpdateChild(context.Context, string, string, dtochild.CreateInput) (domainchild.Child, error)
	DeleteChild(context.Context, string, string) error
}
