package measurement

import (
	"context"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
)

type Service interface {
	ListMeasurements(ctx context.Context, actor domainmeasurement.Actor, childID string) ([]domainmeasurement.Measurement, error)
	SaveMeasurement(ctx context.Context, userID, childID, measurementID string, input dtomeasurement.SaveInput) (domainmeasurement.Measurement, error)
}
