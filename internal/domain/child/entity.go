package child

import (
	"time"
)

type Child struct {
	ID        string    `json:"id" gorm:"type:uuid;default:gen_random_uuid()"`
	FamilyID  string    `json:"family_id"`
	Name      string    `json:"name"`
	BirthDate time.Time `json:"birth_date"`
	Sex       string    `json:"sex"`
}

type Actor struct {
	UserID     string
	CanListAny bool
}
