package immunization

import "time"

type Unit string

const Day Unit = "day"
const Week Unit = "week"
const Month Unit = "month"
const Year Unit = "year"

type Duration struct {
	Value int
	Unit  Unit
}

func (d Duration) AddTo(t time.Time) time.Time {
	var daysPerUnit int
	switch d.Unit {
	case Day:
		daysPerUnit = 1
	case Week:
		daysPerUnit = 7
	case Month:
		daysPerUnit = 30
	case Year:
		daysPerUnit = 365
	}
	return t.AddDate(0, 0, d.Value*daysPerUnit)
}
