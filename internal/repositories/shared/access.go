package shared

import (
	"errors"

	"gorm.io/gorm"
)

// ChildMembership binds the child ID first and the authenticated user ID second.
const ChildMembership = `EXISTS (
	SELECT 1 FROM children
	JOIN family_members ON family_members.family_id = children.family_id
	WHERE children.id = ? AND family_members.user_id = ?
)`

func NotFound(err, notFound error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return notFound
	}
	return err
}

func Changed(result *gorm.DB, notFound error) error {
	if result.Error == nil && result.RowsAffected == 0 {
		return notFound
	}
	return result.Error
}
