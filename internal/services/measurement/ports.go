package measurement

import (
	"context"

	domainchild "growth-tracker/internal/domain/child"
	domainmeasurement "growth-tracker/internal/domain/measurement"
)

type Repository interface {
	ListMeasurements(context.Context, string, string) ([]domainmeasurement.Measurement, error)
	SaveMeasurement(context.Context, domainmeasurement.Measurement) (domainmeasurement.Measurement, error)
}

type ChildFinder interface {
	FindChild(context.Context, string, string) (domainchild.Child, error)
}
