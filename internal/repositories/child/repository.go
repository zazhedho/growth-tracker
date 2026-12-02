package child

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	domainchild "growth-tracker/internal/domain/child"
	repositoryshared "growth-tracker/internal/repositories/shared"
)

type Repository struct {
	db       *gorm.DB
	timezone string
}

func NewRepository(db *gorm.DB, timezone string) *Repository {
	return &Repository{db: db, timezone: timezone}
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

func (r *Repository) CheckMembership(ctx context.Context, userID, childID string) error {
	var child domainchild.Child
	err := childForMember(r.db.WithContext(ctx), userID, childID).Select("id").Take(&child).Error
	return repositoryshared.NotFound(err, domainchild.ErrNotFound)
}

func childForMember(db *gorm.DB, userID, childID string) *gorm.DB {
	return db.Where("id = ?", childID).Where(repositoryshared.ChildMembership, childID, userID)
}

func (r *Repository) UpdateChild(ctx context.Context, userID string, child domainchild.Child) (domainchild.Child, error) {
	var updated domainchild.Child
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := childForMember(tx, userID, child.ID).Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("id").Take(&updated).Error
		if err != nil {
			return repositoryshared.NotFound(err, domainchild.ErrNotFound)
		}
		if err := checkBirthDate(tx, child, r.timezone); err != nil {
			return err
		}
		result := tx.Raw(`
			UPDATE children SET name = ?, birth_date = ?, sex = ?
			WHERE id = ? AND `+repositoryshared.ChildMembership+` RETURNING *`,
			child.Name, child.BirthDate, child.Sex, child.ID, child.ID, userID).Scan(&updated)
		return repositoryshared.Changed(result, domainchild.ErrNotFound)
	})
	return updated, err
}

func checkBirthDate(tx *gorm.DB, child domainchild.Child, timezone string) error {
	var conflict bool
	err := tx.Raw(`
		SELECT COALESCE(?::date > LEAST(
			(SELECT min(measured_on) FROM growth_measurements WHERE child_id = ?),
			(SELECT min(given_on) FROM immunization_records WHERE child_id = ?),
			(SELECT min((updated_at AT TIME ZONE ?)::date) FROM milestone_observations WHERE child_id = ?)
		), false)`, child.BirthDate, child.ID, child.ID, timezone, child.ID).Scan(&conflict).Error
	if err != nil {
		return err
	}
	if conflict {
		return domainchild.ErrBirthDateConflict
	}
	return nil
}

func (r *Repository) DeleteChild(ctx context.Context, userID, childID string) error {
	result := r.db.WithContext(ctx).Exec(`
		DELETE FROM children USING family_members
		WHERE children.id = ? AND family_members.family_id = children.family_id
			AND family_members.user_id = ? AND family_members.role = 'owner'`, childID, userID)
	return repositoryshared.Changed(result, domainchild.ErrNotFound)
}
