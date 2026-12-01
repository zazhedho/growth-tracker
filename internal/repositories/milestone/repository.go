package milestone

import (
	"context"

	"gorm.io/gorm"

	domainmilestone "growth-tracker/internal/domain/milestone"
	domainshared "growth-tracker/internal/domain/shared"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListObservations(ctx context.Context, userID, childID string) ([]domainmilestone.Observation, error) {
	var items []domainmilestone.Observation
	err := r.db.WithContext(ctx).Table("milestone_observations").
		Where("child_id = ? AND "+repositoryshared.ChildMembership, childID, childID, userID).Find(&items).Error
	return items, err
}

func (r *Repository) SaveObservation(ctx context.Context, observation domainmilestone.Observation) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO milestone_observations (child_id, milestone_id, status, created_by, updated_by, updated_at)
		SELECT ?, ?, ?, ?, ?, now() WHERE `+repositoryshared.ChildMembership+`
		ON CONFLICT (child_id, milestone_id) DO UPDATE
		SET status = EXCLUDED.status, updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at`,
		observation.ChildID, observation.MilestoneID, observation.Status, observation.CreatedBy,
		observation.UpdatedBy, observation.ChildID, observation.UpdatedBy)
	return repositoryshared.Changed(result, domainshared.ErrNotFound)
}
