package milestone

import (
	"context"
	"slices"

	domainmilestone "growth-tracker/internal/domain/milestone"
	dtomilestone "growth-tracker/internal/dto/milestone"
)

type Service struct {
	repo     Repository
	children ChildFinder
}

func NewService(repo Repository, children ChildFinder) *Service {
	return &Service{repo: repo, children: children}
}

var milestones = []dtomilestone.Milestone{
	{ID: "social-smile", AgeFrom: 0, AgeUntil: 3, Label: "Membalas senyum saat diajak berinteraksi"},
	{ID: "lift-head", AgeFrom: 0, AgeUntil: 3, Label: "Mulai mendongakkan kepala saat tengkurap"},
	{ID: "look-at-face", AgeFrom: 0, AgeUntil: 3, Label: "Memusatkan pandangan pada wajah orang tua"},
	{ID: "reach-toy", AgeFrom: 3, AgeUntil: 6, Label: "Mencoba meraih benda yang menarik perhatiannya"},
	{ID: "roll-over", AgeFrom: 3, AgeUntil: 6, Label: "Berbalik dari posisi tengkurap ke telentang"},
	{ID: "hold-head-steady", AgeFrom: 3, AgeUntil: 6, Label: "Menjaga kepala tetap tegak dan stabil"},
	{ID: "sit", AgeFrom: 6, AgeUntil: 9, Label: "Mulai duduk sendiri dengan stabil"},
	{ID: "move-toy-between-hands", AgeFrom: 6, AgeUntil: 9, Label: "Memindahkan mainan dari satu tangan ke tangan lain"},
	{ID: "babble", AgeFrom: 6, AgeUntil: 9, Label: "Mengoceh dengan suku kata berulang"},
	{ID: "pull-to-stand", AgeFrom: 9, AgeUntil: 12, Label: "Menarik tubuh untuk berdiri sambil berpegangan"},
	{ID: "imitate-sound", AgeFrom: 9, AgeUntil: 12, Label: "Menirukan bunyi yang baru didengar"},
	{ID: "play-peekaboo", AgeFrom: 9, AgeUntil: 12, Label: "Ikut merespons saat bermain cilukba"},
	{ID: "stand-without-support", AgeFrom: 12, AgeUntil: 18, Label: "Berdiri sendiri tanpa berpegangan"},
	{ID: "call-parents", AgeFrom: 12, AgeUntil: 18, Label: "Memanggil orang tua dengan sebutan seperti Mama atau Papa"},
	{ID: "stack-blocks", AgeFrom: 12, AgeUntil: 18, Label: "Menyusun satu kubus di atas kubus lain"},
	{ID: "stack-four-blocks", AgeFrom: 18, AgeUntil: 24, Label: "Membuat menara dari empat balok"},
	{ID: "roll-ball", AgeFrom: 18, AgeUntil: 24, Label: "Menggelindingkan bola menuju sasaran"},
	{ID: "use-meaningful-words", AgeFrom: 18, AgeUntil: 24, Label: "Memakai tiga sampai enam kata dengan makna yang jelas"},
}

func (s *Service) ListMilestones(ctx context.Context, actor domainmilestone.Actor, childID string) ([]dtomilestone.Milestone, error) {
	if _, err := s.children.FindChild(ctx, actor, childID); err != nil {
		return nil, err
	}
	observations, err := s.repo.ListObservations(ctx, actor, childID)
	if err != nil {
		return nil, err
	}
	status := make(map[string]string, len(observations))
	for _, observation := range observations {
		status[observation.MilestoneID] = observation.Status
	}
	items := slices.Clone(milestones)
	for i := range items {
		items[i].Status = status[items[i].ID]
		if items[i].Status == "" {
			items[i].Status = "unobserved"
		}
	}
	return items, nil
}

func (s *Service) SaveMilestone(ctx context.Context, userID, childID, milestoneID string, input dtomilestone.ObservationInput) error {
	if !slices.ContainsFunc(milestones, func(item dtomilestone.Milestone) bool { return item.ID == milestoneID }) {
		return domainmilestone.ErrNotFound
	}
	switch input.Status {
	case "seen", "not_seen", "unobserved":
	default:
		return domainmilestone.ErrInvalid
	}
	if _, err := s.children.FindChild(ctx, domainmilestone.Actor{UserID: userID}, childID); err != nil {
		return err
	}
	return s.repo.SaveObservation(ctx, domainmilestone.Observation{
		ChildID: childID, MilestoneID: milestoneID, Status: input.Status, CreatedBy: userID, UpdatedBy: userID,
	})
}
