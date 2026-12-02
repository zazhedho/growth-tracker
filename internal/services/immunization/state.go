package immunization

import (
	"cmp"
	"slices"
	"time"

	domainimmunization "growth-tracker/internal/domain/immunization"
)

type childState struct {
	birth   time.Time
	catalog domainimmunization.Catalog
	records []domainimmunization.Record
	choices map[string]string
}

func (s childState) series(vaccine, requested string, date time.Time, preview bool) string {
	if chosen := s.choices[vaccine]; chosen != "" {
		if requested == "" || requested == chosen {
			return chosen
		}
		return ""
	}
	return selectSeries(s.vaccineSeries(vaccine), requested, s.birth, date, preview)
}

func (s childState) vaccineSeries(vaccine string) []domainimmunization.Series {
	var choices []domainimmunization.Series
	for _, series := range s.catalog.Series {
		if series.VaccineCode == vaccine {
			choices = append(choices, series)
		}
	}
	return choices
}

func selectSeries(choices []domainimmunization.Series, requested string, birth, date time.Time, preview bool) string {
	if requested != "" || !ambiguousAge(choices, birth, date) {
		if code := firstFitting(choices, requested, birth, date); code != "" {
			return code
		}
	}
	if preview && len(choices) > 0 {
		return previewSeries(choices, birth, date)
	}
	return ""
}

func firstFitting(choices []domainimmunization.Series, requested string, birth, date time.Time) string {
	for _, series := range choices {
		if requested != "" && series.Code != requested {
			continue
		}
		if series.Selector == "age_at_first_dose" && !matchesAge(series, birth, date) {
			continue
		}
		if requested != "" || series.Selector != "product" || len(choices) == 1 {
			return series.Code
		}
	}
	return ""
}

func ambiguousAge(choices []domainimmunization.Series, birth, date time.Time) bool {
	matches := 0
	for _, series := range choices {
		if series.Selector == "age_at_first_dose" && matchesAge(series, birth, date) {
			matches++
		}
	}
	return matches > 1
}

func previewSeries(choices []domainimmunization.Series, birth, date time.Time) string {
	for _, series := range choices {
		if series.Selector == "age_at_first_dose" && matchesAge(series, birth, date) {
			return series.Code
		}
	}
	return slices.MinFunc(choices, func(a, b domainimmunization.Series) int {
		return minAge(a, birth).Compare(minAge(b, birth))
	}).Code
}

func minAge(series domainimmunization.Series, birth time.Time) time.Time {
	if series.MinAge == nil {
		return birth
	}
	return series.MinAge.AddTo(birth)
}

func matchesAge(series domainimmunization.Series, birth, date time.Time) bool {
	return (series.MinAge == nil || !date.Before(series.MinAge.AddTo(birth))) &&
		(series.MaxAge == nil || date.Before(series.MaxAge.AddTo(birth)))
}

func (s childState) doses(vaccine, series string) []domainimmunization.Dose {
	var doses []domainimmunization.Dose
	for _, dose := range s.catalog.Doses {
		if dose.VaccineCode == vaccine && dose.SeriesCode == series {
			doses = append(doses, dose)
		}
	}
	slices.SortStableFunc(doses, func(a, b domainimmunization.Dose) int { return cmp.Compare(a.DoseNumber, b.DoseNumber) })
	return doses
}

func (s childState) record(vaccine string, dose, occurrence int) *domainimmunization.Record {
	for i := range s.records {
		record := &s.records[i]
		if record.VaccineCode == vaccine && record.DoseNumber == dose && record.Occurrence == occurrence {
			return record
		}
	}
	return nil
}

func (s childState) given(dose domainimmunization.Dose, number, occurrence int) *time.Time {
	record := s.record(dose.VaccineCode, number, occurrence)
	if record == nil {
		return nil
	}
	date := dateOnly(record.GivenOn)
	return &date
}

func (s childState) previous(dose domainimmunization.Dose, occurrence int) (int, *time.Time) {
	switch {
	case dose.Timing.Kind == "repeat" && occurrence > 1:
		return dose.DoseNumber, s.given(dose, dose.DoseNumber, occurrence-1)
	case dose.Timing.Kind == "interval", dose.Timing.Kind == "repeat" && dose.Timing.Recommended.Unit == "":
		return dose.Timing.AfterDose, s.given(dose, dose.Timing.AfterDose, 1)
	case dose.Timing.Kind == "":
		return dose.DoseNumber - 1, s.given(dose, dose.DoseNumber-1, 1)
	default:
		return 0, nil
	}
}

func needsPrevious(dose domainimmunization.Dose, occurrence int) bool {
	switch dose.Timing.Kind {
	case "", "interval":
		return true
	case "repeat":
		return occurrence > 1 || dose.Timing.Recommended.Unit == ""
	default:
		return false
	}
}

func (s childState) dueDate(dose domainimmunization.Dose, occurrence int, earlier *time.Time) (time.Time, bool) {
	if needsPrevious(dose, occurrence) && earlier == nil {
		return time.Time{}, false
	}
	switch dose.Timing.Kind {
	case "":
		return time.Time{}, false
	case "repeat":
		return domainimmunization.DueDate(dose, s.birth, nil, earlier)
	default:
		return domainimmunization.DueDate(dose, s.birth, earlier, nil)
	}
}

func (s childState) status(dose domainimmunization.Dose, occurrence int, today time.Time, recorded bool) (domainimmunization.Status, *string, int) {
	number, earlier := s.previous(dose, occurrence)
	due, hasDue := s.dueDate(dose, occurrence, earlier)
	if dose.Timing.Kind == "" {
		status := optionalStatus(earlier, recorded)
		if status != domainimmunization.NotYet {
			number = 0
		}
		return status, nil, number
	}
	status := domainimmunization.StatusOf(dose, s.birth, today, due, hasDue, recorded)
	if hasDue {
		date := due.Format(time.DateOnly)
		return status, &date, 0
	}
	if recorded {
		return status, nil, 0
	}
	return status, nil, number
}

func (s childState) vaccineSatisfiedByAlternative(vaccine domainimmunization.Vaccine) bool {
	if vaccine.AlternativeGroup == "" {
		return false
	}
	for _, other := range s.catalog.Vaccines {
		if other.Code != vaccine.Code && other.AlternativeGroup == vaccine.AlternativeGroup &&
			slices.ContainsFunc(s.records, func(record domainimmunization.Record) bool { return record.VaccineCode == other.Code }) {
			return true
		}
	}
	return false
}

func inSeriesOrder(candidate domainimmunization.Record, records []domainimmunization.Record) bool {
	return !slices.ContainsFunc(records, func(record domainimmunization.Record) bool {
		return !candidate.InOrderWith(record)
	})
}

func optionalStatus(earlier *time.Time, recorded bool) domainimmunization.Status {
	switch {
	case recorded:
		return domainimmunization.Done
	case earlier != nil:
		return domainimmunization.Due
	default:
		return domainimmunization.NotYet
	}
}

func (s childState) keepsAgeSeries(record domainimmunization.Record) bool {
	doses := s.doses(record.VaccineCode, record.SeriesCode)
	if len(doses) == 0 || doses[0].DoseNumber != record.DoseNumber || record.Occurrence > 1 {
		return true
	}
	for _, series := range s.vaccineSeries(record.VaccineCode) {
		if series.Code == record.SeriesCode && series.Selector == "age_at_first_dose" {
			return matchesAge(series, s.birth, dateOnly(record.GivenOn))
		}
	}
	return true
}
