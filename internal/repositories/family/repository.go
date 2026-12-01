package family

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	domainfamily "growth-tracker/internal/domain/family"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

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

func (r *Repository) ListFamilies(ctx context.Context, userID string) ([]domainfamily.Family, error) {
	families := []domainfamily.Family{}
	err := r.db.WithContext(ctx).Table("families").
		Select("families.*, family_members.role").
		Joins("JOIN family_members ON family_members.family_id = families.id").
		Where("family_members.user_id = ?", userID).Order("families.created_at, families.id").Find(&families).Error
	return families, err
}

func (r *Repository) CreateFamily(ctx context.Context, userID, name string) (domainfamily.Family, error) {
	family := domainfamily.Family{Name: name, Role: "owner"}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&family).Error; err != nil {
			return err
		}
		return tx.Table("family_members").Create(&membership{FamilyID: family.ID, UserID: userID, Role: family.Role}).Error
	})
	return family, err
}

func (r *Repository) CreateInvitation(ctx context.Context, userID, familyID, tokenHash string, expires time.Time) error {
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO family_invitations (token_hash, family_id, expires_at)
		SELECT ?, family_id, ? FROM family_members
		WHERE family_id = ? AND user_id = ? AND role = 'owner'`, tokenHash, expires, familyID, userID)
	return repositoryshared.Changed(result)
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
		result := tx.Table("family_members").Clauses(clause.OnConflict{DoNothing: true}).Create(&member)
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
