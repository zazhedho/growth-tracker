package milestone

import (
	"context"

	dtomilestone "growth-tracker/internal/dto/milestone"
)

type Service interface {
	ListMilestones(context.Context, string, string) ([]dtomilestone.Milestone, error)
	SaveMilestone(context.Context, string, string, string, dtomilestone.ObservationInput) error
}
