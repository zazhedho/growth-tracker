package measurement

import (
	"context"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
)

type Service interface {
	ListMeasurements(context.Context, string, string) ([]domainmeasurement.Measurement, error)
	SaveMeasurement(context.Context, string, string, string, dtomeasurement.SaveInput) (domainmeasurement.Measurement, error)
}
