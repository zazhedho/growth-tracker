package measurement

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
	domainmeasurement "growth-tracker/internal/domain/measurement"
)

type Repository interface {
	ListMeasurements(ctx context.Context, actor domainmeasurement.Actor, childID string) ([]domainmeasurement.Measurement, error)
	SaveMeasurement(ctx context.Context, measurement domainmeasurement.Measurement) (domainmeasurement.Measurement, error)
}

type ChildFinder interface {
	FindChild(ctx context.Context, actor domainmeasurement.Actor, childID string) (domainchild.Child, error)
}
