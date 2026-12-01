package shared

import (
	"errors"

	"gorm.io/gorm"

	domainshared "growth-tracker/internal/domain/shared"
)

// ChildMembership binds the child ID first and the authenticated user ID second.
const ChildMembership = `EXISTS (
	SELECT 1 FROM children
	JOIN family_members ON family_members.family_id = children.family_id
	WHERE children.id = ? AND family_members.user_id = ?
)`

func NotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domainshared.ErrNotFound
	}
	return err
}

func Changed(result *gorm.DB) error {
	if result.Error == nil && result.RowsAffected == 0 {
		return domainshared.ErrNotFound
	}
	return result.Error
}
