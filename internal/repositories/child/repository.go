package child

import (
	"context"

	"gorm.io/gorm"

	domainchild "growth-tracker/internal/domain/child"
	domainshared "growth-tracker/internal/domain/shared"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListChildren(ctx context.Context, userID, familyID string) ([]domainchild.Child, error) {
	var member struct{ FamilyID string }
	db := r.db.WithContext(ctx)
	if err := db.Table("family_members").Select("family_id").Where("family_id = ? AND user_id = ?", familyID, userID).Take(&member).Error; err != nil {
		return nil, repositoryshared.NotFound(err, domainshared.ErrNotFound)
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
	return child, repositoryshared.Changed(result, domainshared.ErrNotFound)
}

func (r *Repository) FindChild(ctx context.Context, userID, childID string) (domainchild.Child, error) {
	var child domainchild.Child
	err := r.db.WithContext(ctx).
		Where("id = ? AND "+repositoryshared.ChildMembership, childID, childID, userID).Take(&child).Error
	return child, repositoryshared.NotFound(err, domainshared.ErrNotFound)
}
