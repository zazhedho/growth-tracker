package family

import (
	"context"
	"errors"
	"time"

	"github.com/zazhedho/gokit"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

const membersTable = "family_members"

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

type membership struct {
	FamilyID string
	UserID   string
	Role     string
}

type invitation struct {
	TokenHash  string
	FamilyID   string
	ExpiresAt  time.Time
	AcceptedAt *time.Time
}

func (r *Repository) ListFamilies(ctx context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error) {
	if actor.CanListAny {
		return r.listAll(ctx, actor.UserID, req)
	}

	families := []domainfamily.Family{}
	err := r.db.WithContext(ctx).Table("families").
		Select("families.*, family_members.role").
		Joins("JOIN family_members ON family_members.family_id = families.id").
		Where("family_members.user_id = ?", actor.UserID).Order("families.created_at, families.id").Find(&families).Error
	return dtofamily.ListResult{Items: families}, err
}

func (r *Repository) listAll(ctx context.Context, userID string, req dtofamily.ListRequest) (dtofamily.ListResult, error) {
	params := gokit.BaseParams{Page: req.Page, Limit: req.Limit}
	opts := gokit.QueryOptions{
		DefaultOrders: []string{"created_at asc", "id asc"},
		BaseQuery: func(db *gorm.DB) *gorm.DB {
			return db.Select("families.*, COALESCE(family_members.role, '') AS role").
				Joins("LEFT JOIN family_members ON family_members.family_id = families.id AND family_members.user_id = ?", userID)
		},
	}
	items, total, err := gokit.NewRepository[domainfamily.Family](r.db).GetAll(ctx, params, opts)
	if err != nil {
		return dtofamily.ListResult{}, err
	}
	return dtofamily.ListResult{Items: items, Total: total, Limit: opts.PageSize(params)}, nil
}

func (r *Repository) ListMembers(ctx context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error) {
	query := r.db.WithContext(ctx).Table("families").
		Select("users.id AS user_id, users.name, users.email, family_members.role").
		Joins(`LEFT JOIN (family_members JOIN users ON users.id = family_members.user_id AND users.deleted_at IS NULL)
			ON family_members.family_id = families.id`).
		Where("families.id = ?", familyID)
	if !actor.CanListAny {
		query = query.Where(`EXISTS (
			SELECT 1 FROM family_members AS caller
			WHERE caller.family_id = families.id AND caller.user_id = ?
		)`, actor.UserID)
	}

	members := []domainfamily.Member{}
	if err := query.Order("(family_members.role = 'owner') DESC, users.name, users.id").Find(&members).Error; err != nil {
		return nil, err
	}
	if len(members) == 0 {
		return nil, domainfamily.ErrNotFound
	}
	if members[0].UserID == "" {
		return members[:0], nil
	}
	return members, nil
}

func (r *Repository) CreateFamily(ctx context.Context, userID, name string) (domainfamily.Family, error) {
	family := domainfamily.Family{Name: name, Role: "owner"}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&family).Error; err != nil {
			return err
		}
		return tx.Table(membersTable).Create(&membership{FamilyID: family.ID, UserID: userID, Role: family.Role}).Error
	})
	return family, err
}

func (r *Repository) CreateInvitation(ctx context.Context, userID, familyID, tokenHash string, expires time.Time) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO family_invitations (token_hash, family_id, expires_at)
		SELECT ?, family_id, ? FROM family_members
		WHERE family_id = ? AND user_id = ? AND role = 'owner'`, tokenHash, expires, familyID, userID)
	return repositoryshared.Changed(result, domainfamily.ErrNotFound)
}

func (r *Repository) AcceptInvitation(ctx context.Context, userID, tokenHash string) (string, error) {
	var invite invitation
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Table("family_invitations").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("token_hash = ?", tokenHash).Take(&invite).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainfamily.ErrInvitation
		}
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if invite.AcceptedAt != nil || !now.Before(invite.ExpiresAt) {
			return domainfamily.ErrInvitation
		}
		member := membership{FamilyID: invite.FamilyID, UserID: userID, Role: "member"}
		result := tx.Table(membersTable).Clauses(clause.OnConflict{DoNothing: true}).Create(&member)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return domainfamily.ErrAlreadyMember
		}
		return tx.Table("family_invitations").Where("token_hash = ?", tokenHash).Update("accepted_at", now).Error
	})
	return invite.FamilyID, err
}

func (r *Repository) DeleteFamily(ctx context.Context, userID, familyID string) error {
	result := r.db.WithContext(ctx).Exec(`
		DELETE FROM families USING family_members
		WHERE families.id = ? AND family_members.family_id = families.id
			AND family_members.user_id = ? AND family_members.role = 'owner'`, familyID, userID)
	return repositoryshared.Changed(result, domainfamily.ErrNotFound)
}

func (r *Repository) RemoveMember(ctx context.Context, userID, familyID, memberID string) error {
	if userID == memberID {
		return r.ownerError(ctx, userID, familyID, domainfamily.ErrOwnerRemoval)
	}
	result := r.db.WithContext(ctx).Exec(`
		DELETE FROM family_members AS target USING family_members AS caller
		WHERE target.family_id = ? AND target.user_id = ? AND target.role = 'member'
			AND caller.family_id = target.family_id AND caller.user_id = ? AND caller.role = 'owner'`,
		familyID, memberID, userID)
	return repositoryshared.Changed(result, domainfamily.ErrNotFound)
}

func (r *Repository) LeaveFamily(ctx context.Context, userID, familyID string) error {
	result := r.db.WithContext(ctx).Exec(`
		DELETE FROM family_members WHERE family_id = ? AND user_id = ? AND role = 'member'`, familyID, userID)
	err := repositoryshared.Changed(result, domainfamily.ErrNotFound)
	if errors.Is(err, domainfamily.ErrNotFound) {
		return r.ownerError(ctx, userID, familyID, domainfamily.ErrOwnerLeave)
	}
	return err
}

func (r *Repository) ownerError(ctx context.Context, userID, familyID string, ownerErr error) error {
	var member membership
	err := r.db.WithContext(ctx).Table(membersTable).Select("role").
		Where("family_id = ? AND user_id = ? AND role = 'owner'", familyID, userID).Take(&member).Error
	if err != nil {
		return repositoryshared.NotFound(err, domainfamily.ErrNotFound)
	}
	return ownerErr
}
