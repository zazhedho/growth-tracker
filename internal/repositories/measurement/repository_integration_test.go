package measurement

import (
	"errors"
	"testing"

	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
	servicemeasurement "growth-tracker/internal/services/measurement"
	"growth-tracker/internal/testutil/pgtest"
)

func TestMeasurementRepositoryReadAllDoesNotAllowWrites(t *testing.T) {
	const (
		ownerID   = "11111111-1111-1111-1111-111111111111"
		adminID   = "22222222-2222-2222-2222-222222222222"
		familyID  = "33333333-3333-3333-3333-333333333333"
		childID   = "44444444-4444-4444-4444-444444444444"
		memberID  = "55555555-5555-5555-5555-555555555555"
		siblingID = "66666666-6666-6666-6666-666666666666"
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
	if err := db.Exec("INSERT INTO children (id, family_id, name, birth_date, sex) VALUES (?, ?, 'Rara', '2024-08-01', 'F'), (?, ?, 'Adik', '2024-08-01', 'M')", childID, familyID, siblingID, familyID).Error; err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	svc := servicemeasurement.NewService(repo, repo)
	ctx := t.Context()
	admin := domainmeasurement.Actor{UserID: adminID, CanListAny: true}
	items, err := svc.ListMeasurements(ctx, admin, childID)
	if err != nil || items == nil || len(items) != 0 {
		t.Fatalf("empty ListMeasurements = %#v, %v", items, err)
	}

	weight, head := 3.15, 34.0
	input := dtomeasurement.SaveInput{MeasuredOn: "2024-08-02", WeightKG: &weight, HeadCM: &head}
	created, err := svc.SaveMeasurement(ctx, ownerID, childID, "", input)
	if err != nil || created.HeadCM == nil || *created.HeadCM != head {
		t.Fatalf("initial measurement = %+v, %v", created, err)
	}
	items, err = svc.ListMeasurements(ctx, admin, childID)
	if err != nil || len(items) != 1 || items[0].ID != created.ID {
		t.Fatalf("ListMeasurements with CanListAny = %+v, %v", items, err)
	}
	if _, err := svc.ListMeasurements(ctx, domainmeasurement.Actor{UserID: adminID}, childID); !errors.Is(err, domainmeasurement.ErrNotFound) {
		t.Fatalf("ListMeasurements without CanListAny = %v, want ErrNotFound", err)
	}

	for _, id := range []string{"", created.ID} {
		if _, err := svc.SaveMeasurement(ctx, adminID, childID, id, input); !errors.Is(err, domainmeasurement.ErrNotFound) {
			t.Errorf("service save with id %q = %v, want ErrNotFound", id, err)
		}
		attempt := created
		attempt.ID, attempt.CreatedBy, attempt.UpdatedBy = id, adminID, adminID
		if _, err := repo.SaveMeasurement(ctx, attempt); !errors.Is(err, domainmeasurement.ErrNotFound) {
			t.Errorf("repository save with id %q = %v, want ErrNotFound", id, err)
		}
	}

	correctedWeight := 3.2
	correction := dtomeasurement.SaveInput{MeasuredOn: input.MeasuredOn, WeightKG: &correctedWeight}
	changed, err := svc.SaveMeasurement(ctx, memberID, childID, created.ID, correction)
	if err != nil || changed.ID != created.ID || changed.CreatedBy != ownerID || changed.UpdatedBy != memberID ||
		changed.WeightKG == nil || *changed.WeightKG != correctedWeight || changed.HeadCM != nil {
		t.Fatalf("cross-member correction = %+v, %v", changed, err)
	}
	if _, err := svc.SaveMeasurement(ctx, memberID, siblingID, created.ID, correction); !errors.Is(err, domainmeasurement.ErrNotFound) {
		t.Fatalf("correction through sibling = %v, want ErrNotFound", err)
	}
}
