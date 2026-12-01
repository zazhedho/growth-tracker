package milestone

import (
	"context"
	"errors"
	"testing"

	domainchild "growth-tracker/internal/domain/child"
	domainmilestone "growth-tracker/internal/domain/milestone"
	dtomilestone "growth-tracker/internal/dto/milestone"
)

type childFinderDouble struct {
	actor   domainmilestone.Actor
	childID string
	err     error
}

func (f *childFinderDouble) FindChild(_ context.Context, actor domainmilestone.Actor, childID string) (domainchild.Child, error) {
	f.actor, f.childID = actor, childID
	return domainchild.Child{}, f.err
}

type repositoryDouble struct {
	Repository
	actor   domainmilestone.Actor
	childID string
}

func (r *repositoryDouble) ListObservations(_ context.Context, actor domainmilestone.Actor, childID string) ([]domainmilestone.Observation, error) {
	r.actor, r.childID = actor, childID
	return []domainmilestone.Observation{{MilestoneID: "social-smile", Status: "seen"}}, nil
}

func TestListMilestonesIncludesUnobserved(t *testing.T) {
	children := &childFinderDouble{}
	repo := &repositoryDouble{}
	actor := domainmilestone.Actor{UserID: "admin", CanListAny: true}
	items, err := NewService(repo, children).ListMilestones(t.Context(), actor, "child")
	if err != nil || len(items) != 18 {
		t.Fatalf("ListMilestones = %+v, %v", items, err)
	}
	if children.actor != actor || children.childID != "child" || repo.actor != actor || repo.childID != "child" {
		t.Fatalf("FindChild got %+v, %q, ListObservations got %+v, %q", children.actor, children.childID, repo.actor, repo.childID)
	}
	var seen int
	for _, item := range items {
		want := "unobserved"
		if item.ID == "social-smile" {
			want = "seen"
			seen++
		}
		if item.Status != want {
			t.Errorf("%s status = %q, want %q", item.ID, item.Status, want)
		}
	}
	if seen != 1 {
		t.Errorf("got %d social-smile entries, want 1", seen)
	}
}

func TestSaveMilestoneRejectsInvalidInput(t *testing.T) {
	svc := NewService(nil, &childFinderDouble{})
	for _, tc := range []struct {
		name, id, status string
		want             error
	}{
		{"unknown milestone", "missing", "seen", domainmilestone.ErrNotFound},
		{"invalid status", "social-smile", "unknown", domainmilestone.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := svc.SaveMilestone(t.Context(), "owner", "child", tc.id, dtomilestone.ObservationInput{Status: tc.status})
			if !errors.Is(err, tc.want) {
				t.Fatalf("SaveMilestone = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestSaveMilestoneChecksMembershipForAdmin(t *testing.T) {
	children := &childFinderDouble{err: domainmilestone.ErrNotFound}
	admin := domainmilestone.Actor{UserID: "admin", CanListAny: true}
	err := NewService(nil, children).SaveMilestone(t.Context(), admin.UserID, "child", "social-smile", dtomilestone.ObservationInput{Status: "seen"})
	if !errors.Is(err, domainmilestone.ErrNotFound) {
		t.Fatalf("SaveMilestone = %v, want ErrNotFound", err)
	}
	if children.actor != (domainmilestone.Actor{UserID: admin.UserID}) || children.childID != "child" {
		t.Fatalf("FindChild got %+v, %q", children.actor, children.childID)
	}
}
