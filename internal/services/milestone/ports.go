package milestone

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
	domainmilestone "growth-tracker/internal/domain/milestone"
)

type Repository interface {
	ListObservations(context.Context, string, string) ([]domainmilestone.Observation, error)
	SaveObservation(context.Context, domainmilestone.Observation) error
}

type ChildFinder interface {
	FindChild(context.Context, string, string) (domainchild.Child, error)
}
