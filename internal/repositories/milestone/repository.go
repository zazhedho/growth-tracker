package milestone

import (
	"context"

	"gorm.io/gorm"

	domainchild "growth-tracker/internal/domain/child"
	domainmilestone "growth-tracker/internal/domain/milestone"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindChild(ctx context.Context, actor domainmilestone.Actor, childID string) (domainchild.Child, error) {
	var child domainchild.Child
	query := r.db.WithContext(ctx).Where("id = ?", childID)
	if !actor.CanListAny {
		query = query.Where(repositoryshared.ChildMembership, childID, actor.UserID)
	}
	err := query.Take(&child).Error
	return child, repositoryshared.NotFound(err, domainmilestone.ErrNotFound)
}

func (r *Repository) ListObservations(ctx context.Context, actor domainmilestone.Actor, childID string) ([]domainmilestone.Observation, error) {
	var items []domainmilestone.Observation
	query := r.db.WithContext(ctx).Table("milestone_observations").Where("child_id = ?", childID)
	if !actor.CanListAny {
		query = query.Where(repositoryshared.ChildMembership, childID, actor.UserID)
	}
	err := query.Find(&items).Error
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
	return repositoryshared.Changed(result, domainmilestone.ErrNotFound)
}
