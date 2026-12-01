package child

import (
	"errors"
	"testing"
	"time"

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
	repo := NewRepository(db)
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
