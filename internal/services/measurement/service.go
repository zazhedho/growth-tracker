package measurement

import (
	"context"
	"math"
	"time"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
)

type Service struct {
	repo     Repository
	children ChildFinder
}

func NewService(repo Repository, children ChildFinder) *Service {
	return &Service{repo: repo, children: children}
}

func (s *Service) ListMeasurements(ctx context.Context, actor domainmeasurement.Actor, childID string) ([]domainmeasurement.Measurement, error) {
	if _, err := s.children.FindChild(ctx, actor, childID); err != nil {
		return nil, err
	}
	return s.repo.ListMeasurements(ctx, actor, childID)
}

func (s *Service) SaveMeasurement(ctx context.Context, userID, childID, measurementID string, input dtomeasurement.SaveInput) (domainmeasurement.Measurement, error) {
	child, err := s.children.FindChild(ctx, domainmeasurement.Actor{UserID: userID}, childID)
	if err != nil {
		return domainmeasurement.Measurement{}, err
	}
	date, err := time.Parse(time.DateOnly, input.MeasuredOn)
	if err != nil || input.MeasuredOn < child.BirthDate.Format(time.DateOnly) || input.MeasuredOn > time.Now().Format(time.DateOnly) ||
		(input.WeightKG == nil && input.LengthCM == nil && input.HeadCM == nil) ||
		!validMeasurement(input.WeightKG, 60) || !validMeasurement(input.LengthCM, 150) || !validMeasurement(input.HeadCM, 100) {
		return domainmeasurement.Measurement{}, domainmeasurement.ErrInvalid
	}
	measurement := domainmeasurement.Measurement{
		ID: measurementID, ChildID: childID, MeasuredOn: date, WeightKG: input.WeightKG, LengthCM: input.LengthCM,
		HeadCM: input.HeadCM, CreatedBy: userID, UpdatedBy: userID,
	}
	return s.repo.SaveMeasurement(ctx, measurement)
}

func validMeasurement(value *float64, maxValue float64) bool {
	return value == nil || (!math.IsNaN(*value) && *value >= 0.01 && *value <= maxValue)
}
