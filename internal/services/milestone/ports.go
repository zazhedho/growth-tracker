package milestone

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
	domainmilestone "growth-tracker/internal/domain/milestone"
)

type Repository interface {
	ListObservations(ctx context.Context, actor domainmilestone.Actor, childID string) ([]domainmilestone.Observation, error)
	SaveObservation(ctx context.Context, observation domainmilestone.Observation) error
}

type ChildFinder interface {
	FindChild(ctx context.Context, actor domainmilestone.Actor, childID string) (domainchild.Child, error)
}
