package immunization

import (
	"time"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

func (s childState) newRecords(input dtoimmunization.RecordInput, given time.Time) []domainimmunization.Record {
	if input.CombinationCode != "" {
		if input.VaccineCode != "" || input.DoseNumber != nil || input.Occurrence != 0 {
			return nil
		}
		return s.combinationRecords(input.CombinationCode, input.SeriesCode, given)
	}
	if input.VaccineCode == "" || input.DoseNumber == nil || input.Occurrence < 0 {
		return nil
	}
	series := s.series(input.VaccineCode, input.SeriesCode, given, false)
	for _, dose := range s.doses(input.VaccineCode, series) {
		if dose.DoseNumber == *input.DoseNumber {
			record, ok := s.newRecord(dose, max(input.Occurrence, 1), given)
			if ok {
				return []domainimmunization.Record{record}
			}
		}
	}
	return nil
}

func (s childState) newRecord(dose domainimmunization.Dose, occurrence int, given time.Time) (domainimmunization.Record, bool) {
	record := domainimmunization.Record{
		VaccineCode: dose.VaccineCode, SeriesCode: dose.SeriesCode, DoseNumber: dose.DoseNumber,
		Occurrence: occurrence, GivenOn: given,
	}
	if (occurrence > 1 && dose.Timing.Kind != "repeat") || s.record(dose.VaccineCode, dose.DoseNumber, occurrence) != nil {
		return record, false
	}
	_, earlier := s.previous(dose, occurrence)
	if needsPrevious(dose, occurrence) && earlier == nil {
		return record, false
	}
	return record, inSeriesOrder(record, s.records)
}

func (s childState) combinationRecords(code, requested string, given time.Time) []domainimmunization.Record {
	for _, combination := range s.catalog.Combinations {
		if combination.Code == code {
			return s.expandCombination(combination, requested, given)
		}
	}
	return nil
}

func (s childState) expandCombination(combination domainimmunization.Combination, requested string, given time.Time) []domainimmunization.Record {
	if requested != "" && combination.Code != "mmrv" {
		return nil
	}
	records := make([]domainimmunization.Record, 0, len(combination.Components))
	for _, vaccine := range combination.Components {
		series := s.combinationSeries(combination.Code, vaccine, requested, given)
		if series == "" {
			return nil
		}
		dose, occurrence := s.nextComponent(vaccine, series, given)
		if occurrence == 0 {
			continue
		}
		record, valid := s.newRecord(dose, occurrence, given)
		if !valid {
			return nil
		}
		record.CombinationCode = &combination.Code
		records = append(records, record)
	}
	return records
}

func (s childState) combinationSeries(combination, vaccine, requested string, given time.Time) string {
	switch {
	case combination == "mmrv" && vaccine == "varicella":
		return s.series(vaccine, requested, given, false)
	case combination == "heksavalen" && s.choices[vaccine] == "":
		return s.series(vaccine, "dtpa-2-4-6", given, false)
	default:
		return s.series(vaccine, "", given, false)
	}
}

func (s childState) nextComponent(vaccine, series string, given time.Time) (domainimmunization.Dose, int) {
	for _, dose := range s.doses(vaccine, series) {
		occurrence := 1
		if dose.Timing.Kind == "repeat" {
			for s.record(vaccine, dose.DoseNumber, occurrence) != nil {
				occurrence++
			}
		}
		status, _, _ := s.status(dose, occurrence, given, s.record(vaccine, dose.DoseNumber, occurrence) != nil)
		if status == domainimmunization.Due || status == domainimmunization.Late {
			return dose, occurrence
		}
	}
	return domainimmunization.Dose{}, 0
}
