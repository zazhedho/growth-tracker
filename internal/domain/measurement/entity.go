package measurement

import (
	"time"
)

type Measurement struct {
	ID         string    `json:"id" gorm:"type:uuid;default:gen_random_uuid()"`
	ChildID    string    `json:"child_id"`
	MeasuredOn time.Time `json:"measured_on"`
	WeightKG   *float64  `json:"weight_kg" gorm:"column:weight_kg"`
	LengthCM   *float64  `json:"length_cm" gorm:"column:length_cm"`
	HeadCM     *float64  `json:"head_cm" gorm:"column:head_cm"`
	CreatedBy  string    `json:"created_by"`
	UpdatedBy  string    `json:"updated_by"`
}

type Actor struct {
	UserID     string
	CanListAny bool
}
