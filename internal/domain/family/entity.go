package family

import (
	"time"
)

type Family struct {
	ID        string    `json:"id" gorm:"type:uuid;default:gen_random_uuid()"`
	Name      string    `json:"name"`
	Role      string    `json:"role" gorm:"->;-:migration"`
	CreatedAt time.Time `json:"-"`
}

type Actor struct {
	UserID     string
	CanListAny bool
}
