package family

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	"growth-tracker/internal/testutil/pgtest"
)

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
		owner = "11111111-1111-1111-1111-111111111111"
		admin = "22222222-2222-2222-2222-222222222222"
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
		if err != nil || len(result.Items) != 1 || result.Items[0].ID != first.ID || result.Items[0].Role != "owner" {
			t.Fatalf("ListFamilies = %+v, %v", result, err)
		}
	})

	t.Run("admin sees every family across pages", func(t *testing.T) {
		actor := domainfamily.Actor{UserID: admin, CanListAny: true}
		for _, tc := range []struct {
			page int
			id   string
			role string
		}{{1, first.ID, ""}, {2, second.ID, "owner"}} {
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
