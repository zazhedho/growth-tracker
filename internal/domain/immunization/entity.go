package immunization

import (
	"cmp"
	"time"
)

type Timing struct {
	Kind        string
	Recommended Duration
	Interval    Duration
	Every       Duration
	AfterDose   int
}

type Dose struct {
	Notes       string
	SourceRef   string
	VaccineCode string
	SeriesCode  string
	Label       string
	DoseNumber  int
	Timing      Timing
	LateAfter   *Duration
	MaxAge      *Duration
}

type Actor struct {
	UserID     string
	CanListAny bool
}

type Schedule struct {
	ID            string
	Code          string
	Name          string
	Source        string
	SourceURL     string
	PublishedYear int
}

type Vaccine struct {
	Code             string
	Name             string
	IsProgram        bool
	IsRegional       bool
	Notes            string
	AlternativeGroup string
}

type Series struct {
	VaccineCode string
	Code        string
	Label       string
	Selector    string
	MinAge      *Duration `gorm:"embedded;embeddedPrefix:min_age_"`
	MaxAge      *Duration `gorm:"embedded;embeddedPrefix:max_age_"`
}

type Combination struct {
	Code       string
	Label      string
	Components []string `gorm:"-"`
}

type Catalog struct {
	Schedule     Schedule
	Vaccines     []Vaccine
	Series       []Series
	Doses        []Dose
	Combinations []Combination
}

type Record struct {
	ID              string `gorm:"type:uuid;default:gen_random_uuid()"`
	ChildID         string
	VaccineCode     string
	SeriesCode      string
	DoseNumber      int
	Occurrence      int
	GivenOn         time.Time
	Place           *string
	Note            *string
	CombinationCode *string
	CreatedBy       string
	UpdatedBy       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (r Record) InOrderWith(other Record) bool {
	if r.VaccineCode != other.VaccineCode {
		return true
	}
	order := cmp.Compare(r.DoseNumber, other.DoseNumber)
	if order == 0 {
		order = cmp.Compare(r.Occurrence, other.Occurrence)
	}
	return order*cmp.Compare(r.GivenOn.Format(time.DateOnly), other.GivenOn.Format(time.DateOnly)) >= 0
}
