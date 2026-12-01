package child

import (
	"context"

	"gorm.io/gorm"

	domainchild "growth-tracker/internal/domain/child"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListChildren(ctx context.Context, actor domainchild.Actor, familyID string) ([]domainchild.Child, error) {
	var family struct{ ID string }
	db := r.db.WithContext(ctx)
	var access *gorm.DB
	if actor.CanListAny {
		access = db.Table("families").Select("id").Where("id = ?", familyID)
	} else {
		access = db.Table("family_members").Select("family_id AS id").Where("family_id = ? AND user_id = ?", familyID, actor.UserID)
	}
	if err := access.Take(&family).Error; err != nil {
		return nil, repositoryshared.NotFound(err, domainchild.ErrNotFound)
	}
	var children []domainchild.Child
	err := db.Where("family_id = ?", familyID).Order("name, id").Find(&children).Error
	return children, err
}

func (r *Repository) CreateChild(ctx context.Context, userID string, child domainchild.Child) (domainchild.Child, error) {
	result := r.db.WithContext(ctx).Raw(`
		INSERT INTO children (family_id, name, birth_date, sex)
		SELECT family_id, ?, ?, ? FROM family_members WHERE family_id = ? AND user_id = ?
		RETURNING *`, child.Name, child.BirthDate, child.Sex, child.FamilyID, userID).Scan(&child)
	return child, repositoryshared.Changed(result, domainchild.ErrNotFound)
}

func (r *Repository) FindChild(ctx context.Context, userID, childID string) (domainchild.Child, error) {
	var child domainchild.Child
	err := r.db.WithContext(ctx).
		Where("id = ? AND "+repositoryshared.ChildMembership, childID, childID, userID).Take(&child).Error
	return child, repositoryshared.NotFound(err, domainchild.ErrNotFound)
}
