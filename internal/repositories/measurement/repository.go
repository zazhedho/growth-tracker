package measurement

import (
	"context"

	"gorm.io/gorm"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	domainshared "growth-tracker/internal/domain/shared"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListMeasurements(ctx context.Context, userID, childID string) ([]domainmeasurement.Measurement, error) {
	var items []domainmeasurement.Measurement
	err := r.db.WithContext(ctx).Table("growth_measurements").
		Where("child_id = ? AND "+repositoryshared.ChildMembership, childID, childID, userID).
		Order("measured_on, id").Find(&items).Error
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
	return measurement, repositoryshared.Changed(result, domainshared.ErrNotFound)
}
