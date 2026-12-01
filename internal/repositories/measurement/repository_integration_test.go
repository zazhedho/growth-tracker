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
		ownerID  = "11111111-1111-1111-1111-111111111111"
		adminID  = "22222222-2222-2222-2222-222222222222"
		familyID = "33333333-3333-3333-3333-333333333333"
		childID  = "44444444-4444-4444-4444-444444444444"
	)
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password, role) VALUES
		(?, 'Owner', 'owner@example.test', 'unused', 'viewer'), (?, 'Admin', 'admin@example.test', 'unused', 'admin')`, ownerID, adminID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO family_members (family_id, user_id, role) VALUES (?, ?, 'owner')", familyID, ownerID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO children (id, family_id, name, birth_date, sex) VALUES (?, ?, 'Rara', '2024-08-01', 'F')", childID, familyID).Error; err != nil {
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

	weight := 3.15
	input := dtomeasurement.SaveInput{MeasuredOn: "2024-08-02", WeightKG: &weight}
	created, err := svc.SaveMeasurement(ctx, ownerID, childID, "", input)
	if err != nil {
		t.Fatal(err)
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
}
