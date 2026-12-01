package milestone

import (
	"context"

	domainmilestone "growth-tracker/internal/domain/milestone"
	dtomilestone "growth-tracker/internal/dto/milestone"
)

type Service interface {
	ListMilestones(ctx context.Context, actor domainmilestone.Actor, childID string) ([]dtomilestone.Milestone, error)
	SaveMilestone(ctx context.Context, userID, childID, milestoneID string, input dtomilestone.ObservationInput) error
}
