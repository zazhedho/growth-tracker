package immunization

import "time"

type Status string

const NotYet Status = "belum_waktunya"
const Due Status = "sudah_bisa"
const Late Status = "terlambat"
const PastLimit Status = "lewat_batas"
const Done Status = "sudah"
const NotNeeded Status = "tidak_diperlukan"

func DueDate(d Dose, birth time.Time, previousGiven *time.Time, lastOccurrence *time.Time) (time.Time, bool) {
	switch d.Timing.Kind {
	case "age":
		return d.Timing.Recommended.AddTo(birth), true
	case "interval":
		if previousGiven == nil {
			return time.Time{}, false
		}
		return d.Timing.Interval.AddTo(*previousGiven), true
	case "repeat":
		if lastOccurrence == nil {
			return d.Timing.Recommended.AddTo(birth), true
		}
		return d.Timing.Every.AddTo(*lastOccurrence), true
	default:
		return time.Time{}, false
	}
}

func StatusOf(d Dose, birth, today time.Time, due time.Time, hasDue bool, recorded bool) Status {
	switch {
	case recorded:
		return Done
	case d.MaxAge != nil && !today.Before(d.MaxAge.AddTo(birth)):
		return PastLimit
	case !hasDue:
		return NotYet
	case today.Before(due):
		return NotYet
	case d.LateAfter != nil && !today.Before(d.LateAfter.AddTo(due)):
		return Late
	default:
		return Due
	}
}
