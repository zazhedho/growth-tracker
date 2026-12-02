package immunization

import (
	"cmp"
	"slices"
	"time"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

func (s childState) view(today time.Time) dtoimmunization.View {
	schedule := s.catalog.Schedule
	view := dtoimmunization.View{
		Schedule:      dtoimmunization.ScheduleView{Name: schedule.Name, Source: schedule.Source, Year: schedule.PublishedYear, URL: schedule.SourceURL},
		SeriesOptions: s.seriesOptions(), Combinations: make([]dtoimmunization.CombinationView, 0, len(s.catalog.Combinations)),
	}
	for _, combination := range s.catalog.Combinations {
		view.Combinations = append(view.Combinations, dtoimmunization.CombinationView{
			Option: dtoimmunization.Option{Code: combination.Code, Label: combination.Label}, Components: combination.Components,
		})
	}
	var next []dtoimmunization.DoseView
	bands := [6][]dtoimmunization.DoseView{}
	for _, vaccine := range s.catalog.Vaccines {
		for _, dose := range s.vaccineViews(vaccine, today) {
			index := bandIndex(s.birth, dose.DueOn)
			bands[index] = append(bands[index], dose)
			if includeInNext(dose) {
				next = append(next, dose)
			}
		}
	}
	view.Bands = populatedBands(bands)
	view.Next = nextDoses(next)
	return view
}

func (s childState) seriesOptions() map[string][]dtoimmunization.Option {
	options := make(map[string][]dtoimmunization.Option)
	for _, series := range s.catalog.Series {
		if s.choices[series.VaccineCode] == "" {
			option := dtoimmunization.Option{Code: series.Code, Label: series.Label}
			options[series.VaccineCode] = append(options[series.VaccineCode], option)
		}
	}
	return options
}

func (s childState) vaccineViews(vaccine domainimmunization.Vaccine, today time.Time) []dtoimmunization.DoseView {
	series := s.series(vaccine.Code, "", today, false)
	requiresChoice := false
	if series == "" {
		series = s.series(vaccine.Code, "", today, true)
		requiresChoice = ambiguousAge(s.vaccineSeries(vaccine.Code), s.birth, today) ||
			slices.ContainsFunc(s.catalog.Series, func(option domainimmunization.Series) bool {
				return option.VaccineCode == vaccine.Code && option.Code == series && option.Selector == "product"
			})
	}
	alternative := s.vaccineSatisfiedByAlternative(vaccine)
	var views []dtoimmunization.DoseView
	for _, dose := range s.doses(vaccine.Code, series) {
		for occurrence := range s.occurrences(dose) {
			view := s.doseView(vaccine, dose, occurrence+1, today, alternative)
			view.RequiresSeriesChoice = requiresChoice
			views = append(views, view)
		}
	}
	return views
}

func (s childState) occurrences(dose domainimmunization.Dose) int {
	count := 1
	if dose.Timing.Kind == "repeat" {
		for _, record := range s.records {
			if record.VaccineCode == dose.VaccineCode && record.DoseNumber == dose.DoseNumber {
				count = max(count, record.Occurrence+1)
			}
		}
	}
	return count
}

func (s childState) doseView(vaccine domainimmunization.Vaccine, dose domainimmunization.Dose, occurrence int, today time.Time, alternative bool) dtoimmunization.DoseView {
	record := s.record(vaccine.Code, dose.DoseNumber, occurrence)
	status, due, awaiting := s.status(dose, occurrence, today, record != nil)
	note := dose.Notes
	if note == "" {
		note = vaccine.Notes
	}
	view := dtoimmunization.DoseView{
		VaccineCode: vaccine.Code, VaccineName: vaccine.Name, SeriesCode: dose.SeriesCode,
		DoseNumber: dose.DoseNumber, Occurrence: occurrence, Label: dose.Label, Status: status,
		DueOn: due, IsProgram: vaccine.IsProgram, IsRegional: vaccine.IsRegional, IsOptional: dose.Timing.Kind == "",
		Note: note, SourceRef: dose.SourceRef, AwaitingDose: awaiting,
	}
	switch {
	case record != nil:
		value := recordView(*record)
		view.Record = &value
	case alternative:
		view.Status = domainimmunization.NotNeeded
	}
	return view
}

func bandIndex(birth time.Time, dueOn *string) int {
	if dueOn == nil {
		return 5
	}
	for index, days := range []int{30, 12 * 30, 2 * 365, 5 * 365} {
		if *dueOn < birth.AddDate(0, 0, days).Format(time.DateOnly) {
			return index
		}
	}
	return 4
}

func populatedBands(bands [6][]dtoimmunization.DoseView) []dtoimmunization.Band {
	labels := [6]string{"Lahir–<1 bulan", "1–<12 bulan", "12 bulan–<2 tahun", "2–<5 tahun", "5 tahun ke atas", "Dosis lanjutan"}
	out := make([]dtoimmunization.Band, 0, len(bands))
	for index, doses := range bands {
		if len(doses) == 0 {
			continue
		}
		if doses[0].DueOn != nil {
			slices.SortStableFunc(doses, func(a, b dtoimmunization.DoseView) int {
				return cmp.Compare(*a.DueOn, *b.DueOn)
			})
		}
		out = append(out, dtoimmunization.Band{Label: labels[index], Doses: doses})
	}
	return out
}

func includeInNext(dose dtoimmunization.DoseView) bool {
	return dose.DueOn != nil && !dose.IsOptional && !dose.RequiresSeriesChoice && nextPriority(dose.Status) < 3
}

func nextDoses(doses []dtoimmunization.DoseView) []dtoimmunization.DoseView {
	slices.SortStableFunc(doses, func(a, b dtoimmunization.DoseView) int {
		if rank := nextPriority(a.Status) - nextPriority(b.Status); rank != 0 {
			return rank
		}
		switch {
		case *a.DueOn < *b.DueOn:
			return -1
		case *a.DueOn > *b.DueOn:
			return 1
		default:
			return 0
		}
	})
	return append([]dtoimmunization.DoseView{}, doses[:min(2, len(doses))]...)
}

func nextPriority(status domainimmunization.Status) int {
	switch status {
	case domainimmunization.Late:
		return 0
	case domainimmunization.Due:
		return 1
	case domainimmunization.NotYet:
		return 2
	default:
		return 3
	}
}
