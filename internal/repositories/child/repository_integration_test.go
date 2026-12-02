package child

import (
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	domainchild "growth-tracker/internal/domain/child"
	"growth-tracker/internal/testutil/pgtest"
)

func TestChildRepositoryListAndCreateAccess(t *testing.T) {
	const (
		owner   = "11111111-1111-1111-1111-111111111111"
		admin   = "22222222-2222-2222-2222-222222222222"
		missing = "33333333-3333-3333-3333-333333333333"
		family  = "44444444-4444-4444-4444-444444444444"
		empty   = "55555555-5555-5555-5555-555555555555"
		member  = "66666666-6666-6666-6666-666666666666"
	)
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password) VALUES
		(?, 'Owner', 'owner@example.test', 'unused'), (?, 'Admin', 'admin@example.test', 'unused'),
		(?, 'Member', 'member@example.test', 'unused')`, owner, admin, member).Error; err != nil {
		t.Fatal(err)
	}

	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'First'), (?, 'Empty')", family, empty).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO family_members (family_id, user_id, role) VALUES (?, ?, 'owner'), (?, ?, 'member')", family, owner, family, member).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db, "UTC")
	input := domainchild.Child{FamilyID: family, Name: "Rara", BirthDate: time.Date(2024, time.August, 1, 0, 0, 0, 0, time.UTC), Sex: "F"}
	child, err := repo.CreateChild(t.Context(), owner, input)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("family member sees the owner's child", func(t *testing.T) {
		children, err := repo.ListChildren(t.Context(), domainchild.Actor{UserID: member}, family)
		if err != nil || len(children) != 1 || children[0].ID != child.ID {
			t.Fatalf("ListChildren = %+v, %v", children, err)
		}
	})

	t.Run("non-member admin sees children when opted in", func(t *testing.T) {
		actor := domainchild.Actor{UserID: admin, CanListAny: true}
		children, err := repo.ListChildren(t.Context(), actor, family)
		if err != nil || len(children) != 1 || children[0].ID != child.ID {
			t.Fatalf("ListChildren = %+v, %v", children, err)
		}
	})

	t.Run("non-member admin needs opt-in", func(t *testing.T) {
		_, err := repo.ListChildren(t.Context(), domainchild.Actor{UserID: admin}, family)
		if !errors.Is(err, domainchild.ErrNotFound) {
			t.Fatalf("ListChildren = %v, want ErrNotFound", err)
		}
	})

	t.Run("non-member admin cannot create", func(t *testing.T) {
		_, err := repo.CreateChild(t.Context(), admin, input)
		if !errors.Is(err, domainchild.ErrNotFound) {
			t.Fatalf("CreateChild = %v, want ErrNotFound", err)
		}
	})

	t.Run("empty family returns an empty array", func(t *testing.T) {
		actor := domainchild.Actor{UserID: admin, CanListAny: true}
		children, err := repo.ListChildren(t.Context(), actor, empty)
		if err != nil || children == nil || len(children) != 0 {
			t.Fatalf("ListChildren = %#v, %v", children, err)
		}
	})

	t.Run("unknown family is not found even with opt-in", func(t *testing.T) {
		actor := domainchild.Actor{UserID: admin, CanListAny: true}
		_, err := repo.ListChildren(t.Context(), actor, missing)
		if !errors.Is(err, domainchild.ErrNotFound) {
			t.Fatalf("ListChildren = %v, want ErrNotFound", err)
		}
	})
}

func TestChildWriteRecordDatesAndCascades(t *testing.T) {
	const userID = "11111111-1111-1111-1111-111111111111"
	const familyID = "22222222-2222-2222-2222-222222222222"
	db := pgtest.Open(t)
	execFixture(t, db, "INSERT INTO users (id, name, email, password) VALUES (?, 'Owner', 'owner@example.test', 'unused')", userID)
	execFixture(t, db, "INSERT INTO families (id, name) VALUES (?, 'Family')", familyID)
	execFixture(t, db, "INSERT INTO family_members (family_id, user_id, role) VALUES (?, ?, 'owner')", familyID, userID)
	repo := NewRepository(db, "Asia/Jakarta")
	date := time.Date(2024, time.August, 2, 0, 0, 0, 0, time.UTC)
	recordDate := date.Format(time.DateOnly)
	for _, fixture := range []struct{ table, insert, recordedAt string }{
		{"growth_measurements", `INSERT INTO growth_measurements (child_id, created_by, updated_by, measured_on, weight_kg)
			VALUES (?, ?, ?, ?, 4)`, recordDate},
		{"milestone_observations", `INSERT INTO milestone_observations (child_id, created_by, updated_by, updated_at, milestone_id, status)
			VALUES (?, ?, ?, ?, 'smile', 'seen')`, "2024-08-01T18:00:00Z"},
		{"immunization_records", `INSERT INTO immunization_records (child_id, created_by, updated_by, given_on, vaccine_code, series_code, dose_number)
			VALUES (?, ?, ?, ?, 'hb', 'hb-0', 0)`, recordDate},
	} {
		t.Run(fixture.table, func(t *testing.T) {
			child, err := repo.CreateChild(t.Context(), userID, domainchild.Child{FamilyID: familyID, Name: "Rara", BirthDate: date.AddDate(0, 0, -1), Sex: "F"})
			if err != nil {
				t.Fatal(err)
			}
			execFixture(t, db, fixture.insert, child.ID, userID, userID, fixture.recordedAt)
			execFixture(t, db, "INSERT INTO immunization_child_series (child_id, vaccine_code, series_code) VALUES (?, 'hb', 'hb-0')", child.ID)
			child.BirthDate = date
			got, err := repo.UpdateChild(t.Context(), userID, child)
			if err != nil || !got.BirthDate.Equal(date) {
				t.Fatalf("UpdateChild on record date = %+v, %v", got, err)
			}
			child.BirthDate = date.AddDate(0, 0, 1)
			if _, err = repo.UpdateChild(t.Context(), userID, child); !errors.Is(err, domainchild.ErrBirthDateConflict) {
				t.Fatalf("UpdateChild after record date = %v", err)
			}
			if err := repo.DeleteChild(t.Context(), userID, child.ID); err != nil {
				t.Fatal(err)
			}
			assertDeleted(t, db, fixture.table, "child_id", child.ID)
			assertDeleted(t, db, "immunization_child_series", "child_id", child.ID)
			assertDeleted(t, db, "children", "id", child.ID)
		})
	}
}

func execFixture(t *testing.T, db *gorm.DB, query string, args ...any) {
	t.Helper()
	if err := db.Exec(query, args...).Error; err != nil {
		t.Fatal(err)
	}
}

func assertDeleted(t *testing.T, db *gorm.DB, table, column, id string) {
	t.Helper()
	var count int64
	if err := db.Table(table).Where(clause.Eq{Column: column, Value: id}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("%s rows = %d, error %v", table, count, err)
	}
}
