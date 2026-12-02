package family

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	"growth-tracker/internal/testutil/pgtest"
)

const (
	ownerRole     = "owner"
	fixtureOwner  = "11111111-1111-1111-1111-111111111111"
	fixtureMember = "22222222-2222-2222-2222-222222222222"
)

func TestFamilyRepositoryListMembers(t *testing.T) {
	const (
		familyID   = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
		ownerID    = fixtureOwner
		ayuID      = fixtureMember
		bayuID     = "33333333-3333-3333-3333-333333333333"
		deletedID  = "44444444-4444-4444-4444-444444444444"
		outsiderID = "55555555-5555-5555-5555-555555555555"
	)
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password, deleted_at) VALUES
		(?, 'Zara', 'zara@example.test', 'unused', NULL),
		(?, 'Ayu', 'ayu@example.test', 'unused', NULL),
		(?, 'Bayu', 'bayu@example.test', 'unused', NULL),
		(?, 'Deleted', 'deleted@example.test', 'unused', now()),
		(?, 'Outsider', 'outsider@example.test', 'unused', NULL)`, ownerID, ayuID, bayuID, deletedID, outsiderID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO families (id, name) VALUES (?, 'Family')", familyID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO family_members (family_id, user_id, role) VALUES
		(?, ?, 'member'), (?, ?, 'owner'), (?, ?, 'member'), (?, ?, 'member')`,
		familyID, bayuID, familyID, ownerID, familyID, ayuID, familyID, deletedID).Error; err != nil {
		t.Fatal(err)
	}

	repo := NewRepository(db)
	const memberRole = "member"
	want := []domainfamily.Member{
		{UserID: ownerID, Name: "Zara", Email: "zara@example.test", Role: ownerRole},
		{UserID: ayuID, Name: "Ayu", Email: "ayu@example.test", Role: memberRole},
		{UserID: bayuID, Name: "Bayu", Email: "bayu@example.test", Role: memberRole},
	}
	for _, tc := range []struct {
		name     string
		actor    domainfamily.Actor
		familyID string
		want     []domainfamily.Member
		err      error
	}{
		{memberRole, domainfamily.Actor{UserID: ayuID}, familyID, want, nil},
		{"outsider", domainfamily.Actor{UserID: outsiderID}, familyID, nil, domainfamily.ErrNotFound},
		{"admin all", domainfamily.Actor{UserID: outsiderID, CanListAny: true}, familyID, want, nil},
		{"unknown family", domainfamily.Actor{UserID: outsiderID, CanListAny: true}, outsiderID, nil, domainfamily.ErrNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := repo.ListMembers(t.Context(), tc.actor, tc.familyID)
			if !errors.Is(err, tc.err) || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ListMembers = %+v, %v; want %+v, %v", got, err, tc.want, tc.err)
			}
		})
	}

	if err := db.Exec("UPDATE users SET deleted_at = now() WHERE id IN ?", []string{ownerID, ayuID, bayuID}).Error; err != nil {
		t.Fatal(err)
	}
	members, err := repo.ListMembers(t.Context(), domainfamily.Actor{UserID: outsiderID, CanListAny: true}, familyID)
	if err != nil || members == nil || len(members) != 0 {
		t.Fatalf("ListMembers with no live users = %+v, %v; want empty slice", members, err)
	}
}

func TestGrowthListAnyMigrationGrants(t *testing.T) {
	db := pgtest.Open(t)
	type grant struct{ Role, Resource string }
	var grants []grant
	if err := db.Raw(`
		SELECT r.name AS role, p.resource
		FROM role_permissions rp
		JOIN roles r ON r.id = rp.role_id AND r.deleted_at IS NULL
		JOIN permissions p ON p.id = rp.permission_id AND p.deleted_at IS NULL
		WHERE r.name IN ('admin', 'superadmin') AND p.action = 'list_any'
	`).Scan(&grants).Error; err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"admin", "superadmin"} {
		for _, resource := range []string{"family", "child", "measurement", "milestone"} {
			if !slices.Contains(grants, grant{Role: role, Resource: resource}) {
				t.Errorf("missing %s grant for %s:list_any", role, resource)
			}
		}
	}
}

func TestFamilyRepositoryListAndInvitationAccess(t *testing.T) {
	const (
		owner = fixtureOwner
		admin = fixtureMember
	)
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password) VALUES
		(?, 'Owner', 'owner@example.test', 'unused'), (?, 'Admin', 'admin@example.test', 'unused')`, owner, admin).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	first, err := repo.CreateFamily(t.Context(), owner, "First")
	if err != nil {
		t.Fatal(err)
	}
	second, err := repo.CreateFamily(t.Context(), admin, "Second")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("member sees only their family", func(t *testing.T) {
		result, err := repo.ListFamilies(t.Context(), domainfamily.Actor{UserID: owner}, dtofamily.ListRequest{Limit: 1})
		if err != nil || len(result.Items) != 1 || result.Items[0].ID != first.ID || result.Items[0].Role != ownerRole {
			t.Fatalf("ListFamilies = %+v, %v", result, err)
		}
	})

	t.Run("admin sees every family across pages", func(t *testing.T) {
		actor := domainfamily.Actor{UserID: admin, CanListAny: true}
		for _, tc := range []struct {
			page int
			id   string
			role string
		}{{1, first.ID, ""}, {2, second.ID, ownerRole}} {
			result, err := repo.ListFamilies(t.Context(), actor, dtofamily.ListRequest{Page: tc.page, Limit: 1})
			if err != nil || result.Total != 2 || result.Limit != 1 || len(result.Items) != 1 ||
				result.Items[0].ID != tc.id || result.Items[0].Role != tc.role {
				t.Fatalf("page %d = %+v, %v", tc.page, result, err)
			}
		}
	})

	t.Run("non-member cannot invite", func(t *testing.T) {
		err := repo.CreateInvitation(t.Context(), admin, first.ID, strings.Repeat("a", 64), time.Now().Add(time.Hour))
		if !errors.Is(err, domainfamily.ErrNotFound) {
			t.Fatalf("CreateInvitation = %v, want ErrNotFound", err)
		}
	})
}

func TestDeleteFamilyCascades(t *testing.T) {
	const ownerID = fixtureOwner
	const memberID = fixtureMember
	const invitations = "family_invitations"
	const memberships = "family_members"
	db := pgtest.Open(t)
	if err := db.Exec(`INSERT INTO users (id, name, email, password) VALUES
		(?, 'Owner', 'owner@example.test', 'unused'), (?, 'Member', 'member@example.test', 'unused')`, ownerID, memberID).Error; err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(db)
	ctx := t.Context()
	family, err := repo.CreateFamily(ctx, ownerID, "Family")
	if err != nil {
		t.Fatal(err)
	}
	hash := strings.Repeat("a", 64)
	if err := repo.CreateInvitation(ctx, ownerID, family.ID, hash, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AcceptInvitation(ctx, memberID, hash); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO children (family_id, name, birth_date, sex) VALUES (?, 'Rara', '2024-08-01', 'F')", family.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteFamily(ctx, memberID, family.ID); !errors.Is(err, domainfamily.ErrNotFound) {
		t.Fatalf("member delete = %v", err)
	}
	if err := repo.DeleteFamily(ctx, ownerID, family.ID); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{invitations, memberships, "children", "families"} {
		var count int64
		if err := db.Table(table).Count(&count).Error; err != nil || count != 0 {
			t.Fatalf("%s rows = %d, error %v", table, count, err)
		}
	}
}
