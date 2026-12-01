package measurement

import (
	"context"

	"gorm.io/gorm"

	domainchild "growth-tracker/internal/domain/child"
	domainmeasurement "growth-tracker/internal/domain/measurement"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindChild(ctx context.Context, actor domainmeasurement.Actor, childID string) (domainchild.Child, error) {
	var child domainchild.Child
	query := r.db.WithContext(ctx).Where("id = ?", childID)
	if !actor.CanListAny {
		query = query.Where(repositoryshared.ChildMembership, childID, actor.UserID)
	}
	err := query.Take(&child).Error
	return child, repositoryshared.NotFound(err, domainmeasurement.ErrNotFound)
}

func (r *Repository) ListMeasurements(ctx context.Context, actor domainmeasurement.Actor, childID string) ([]domainmeasurement.Measurement, error) {
	var items []domainmeasurement.Measurement
	query := r.db.WithContext(ctx).Table("growth_measurements").Where("child_id = ?", childID)
	if !actor.CanListAny {
		query = query.Where(repositoryshared.ChildMembership, childID, actor.UserID)
	}
	err := query.Order("measured_on, id").Find(&items).Error
	return items, err
}

func (r *Repository) SaveMeasurement(ctx context.Context, measurement domainmeasurement.Measurement) (domainmeasurement.Measurement, error) {
	db := r.db.WithContext(ctx)
	if measurement.ID == "" {
		db = db.Raw(`
			INSERT INTO growth_measurements (child_id, measured_on, weight_kg, length_cm, head_cm, created_by, updated_by)
			SELECT ?, ?, ?, ?, ?, ?, ? WHERE `+repositoryshared.ChildMembership+` RETURNING *`,
			measurement.ChildID, measurement.MeasuredOn, measurement.WeightKG, measurement.LengthCM, measurement.HeadCM,
			measurement.CreatedBy, measurement.UpdatedBy, measurement.ChildID, measurement.CreatedBy)
	} else {
		db = db.Raw(`
			UPDATE growth_measurements
			SET measured_on = ?, weight_kg = ?, length_cm = ?, head_cm = ?, updated_by = ?
			WHERE id = ? AND child_id = ? AND `+repositoryshared.ChildMembership+` RETURNING *`,
			measurement.MeasuredOn, measurement.WeightKG, measurement.LengthCM, measurement.HeadCM, measurement.UpdatedBy,
			measurement.ID, measurement.ChildID, measurement.ChildID, measurement.UpdatedBy)
	}
	result := db.Scan(&measurement)
	return measurement, repositoryshared.Changed(result, domainmeasurement.ErrNotFound)
}
