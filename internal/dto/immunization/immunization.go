package immunization

import domainimmunization "growth-tracker/internal/domain/immunization"

type View struct {
	Schedule      ScheduleView        `json:"schedule"`
	Next          []DoseView          `json:"next"`
	Bands         []Band              `json:"bands"`
	SeriesOptions map[string][]Option `json:"series_options"`
	Combinations  []CombinationView   `json:"combinations"`
}

type ScheduleView struct {
	Name   string `json:"name"`
	Source string `json:"source"`
	Year   int    `json:"year"`
	URL    string `json:"url"`
}

type Option struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type CombinationView struct {
	Option
	Components []string `json:"components"`
}

type Band struct {
	Label string     `json:"label"`
	Doses []DoseView `json:"doses"`
}

type DoseView struct {
	RequiresSeriesChoice bool                      `json:"requires_series_choice,omitempty"`
	VaccineCode          string                    `json:"vaccine_code"`
	VaccineName          string                    `json:"vaccine_name"`
	SeriesCode           string                    `json:"series_code"`
	DoseNumber           int                       `json:"dose_number"`
	Occurrence           int                       `json:"occurrence"`
	Label                string                    `json:"label"`
	Status               domainimmunization.Status `json:"status"`
	DueOn                *string                   `json:"due_on"`
	IsProgram            bool                      `json:"is_program"`
	IsRegional           bool                      `json:"is_regional"`
	IsOptional           bool                      `json:"is_optional"`
	Note                 string                    `json:"note"`
	SourceRef            string                    `json:"source_ref"`
	Record               *RecordView               `json:"record"`
	AwaitingDose         int                       `json:"awaiting_dose"`
}

type RecordView struct {
	ID              string  `json:"id"`
	ChildID         string  `json:"child_id"`
	VaccineCode     string  `json:"vaccine_code"`
	SeriesCode      string  `json:"series_code"`
	DoseNumber      int     `json:"dose_number"`
	Occurrence      int     `json:"occurrence"`
	GivenOn         string  `json:"given_on"`
	Place           *string `json:"place"`
	Note            *string `json:"note"`
	CombinationCode *string `json:"combination_code"`
	CreatedBy       string  `json:"created_by"`
	UpdatedBy       string  `json:"updated_by"`
}

type UpdateInput struct {
	GivenOn string  `json:"given_on"`
	Place   *string `json:"place"`
	Note    *string `json:"note"`
}

type RecordInput struct {
	UpdateInput
	VaccineCode     string `json:"vaccine_code"`
	DoseNumber      *int   `json:"dose_number"`
	Occurrence      int    `json:"occurrence"`
	SeriesCode      string `json:"series_code"`
	CombinationCode string `json:"combination_code"`
}
