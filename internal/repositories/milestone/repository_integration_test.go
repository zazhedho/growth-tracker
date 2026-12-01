package milestone

import (
	"errors"
	"testing"

	domainmilestone "growth-tracker/internal/domain/milestone"
	dtomilestone "growth-tracker/internal/dto/milestone"
	servicemilestone "growth-tracker/internal/services/milestone"
	"growth-tracker/internal/testutil/pgtest"
)

func TestMilestoneRepositoryReadAllDoesNotAllowWrites(t *testing.T) {
	const (
		ownerID       = "11111111-1111-1111-1111-111111111111"
		adminID       = "22222222-2222-2222-2222-222222222222"
		familyID      = "33333333-3333-3333-3333-333333333333"
		childID       = "44444444-4444-4444-4444-444444444444"
		memberID      = "55555555-5555-5555-5555-555555555555"
		sharedChildID = "66666666-6666-6666-6666-666666666666"
	)
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password, role) VALUES
		(?, 'Owner', 'owner@example.test', 'unused', 'viewer'), (?, 'Admin', 'admin@example.test', 'unused', 'admin'),
		(?, 'Member', 'member@example.test', 'unused', 'viewer')`, ownerID, adminID, memberID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO family_members (family_id, user_id, role) VALUES (?, ?, 'owner'), (?, ?, 'member')", familyID, ownerID, familyID, memberID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO children (id, family_id, name, birth_date, sex) VALUES (?, ?, 'Rara', '2024-08-01', 'F'), (?, ?, 'Adik', '2024-08-01', 'M')", childID, familyID, sharedChildID, familyID).Error; err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	svc := servicemilestone.NewService(repo, repo)
	ctx := t.Context()
	admin := domainmilestone.Actor{UserID: adminID, CanListAny: true}
	const milestoneID = "social-smile"
	input := dtomilestone.ObservationInput{Status: "seen"}
	if err := svc.SaveMilestone(ctx, ownerID, childID, milestoneID, input); err != nil {
		t.Fatal(err)
	}
	items, err := repo.ListObservations(ctx, admin, childID)
	assertSeenObservation(t, "with CanListAny", items, err, milestoneID)
	list, err := svc.ListMilestones(ctx, admin, childID)
	if err != nil || len(list) != 18 || list[0].ID != milestoneID || list[0].Status != "seen" {
		t.Fatalf("ListMilestones with CanListAny = %+v, %v", list, err)
	}
	memberOnly := domainmilestone.Actor{UserID: adminID}
	if items, err := repo.ListObservations(ctx, memberOnly, childID); err != nil || len(items) != 0 {
		t.Fatalf("ListObservations without CanListAny = %+v, %v", items, err)
	}
	if _, err := svc.ListMilestones(ctx, memberOnly, childID); !errors.Is(err, domainmilestone.ErrNotFound) {
		t.Fatalf("ListMilestones without CanListAny = %v, want ErrNotFound", err)
	}

	for _, id := range []string{milestoneID, "lift-head"} {
		input.Status = "not_seen"
		if err := svc.SaveMilestone(ctx, adminID, childID, id, input); !errors.Is(err, domainmilestone.ErrNotFound) {
			t.Errorf("service save %q = %v, want ErrNotFound", id, err)
		}
		attempt := domainmilestone.Observation{
			ChildID: childID, MilestoneID: id, Status: input.Status, CreatedBy: adminID, UpdatedBy: adminID,
		}
		if err := repo.SaveObservation(ctx, attempt); !errors.Is(err, domainmilestone.ErrNotFound) {
			t.Errorf("repository save %q = %v, want ErrNotFound", id, err)
		}
	}
	items, err = repo.ListObservations(ctx, admin, childID)
	assertSeenObservation(t, "after denied saves", items, err, milestoneID)

	input.Status = "seen"
	if err := svc.SaveMilestone(ctx, memberID, sharedChildID, milestoneID, input); err != nil {
		t.Fatal(err)
	}
	list, err = svc.ListMilestones(ctx, domainmilestone.Actor{UserID: ownerID}, sharedChildID)
	if err != nil || len(list) == 0 || list[0].ID != milestoneID || list[0].Status != "seen" {
		t.Fatalf("owner's list after member saves = %+v, %v", list, err)
	}
}

func assertSeenObservation(t *testing.T, when string, items []domainmilestone.Observation, err error, milestoneID string) {
	t.Helper()
	if err != nil || len(items) != 1 || items[0].MilestoneID != milestoneID || items[0].Status != "seen" {
		t.Fatalf("ListObservations %s = %+v, %v", when, items, err)
	}
}
