package immunization

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

type Service struct {
	repo     Repository
	children ChildFinder
	now      func() time.Time
}

func NewService(repo Repository, children ChildFinder) *Service {
	return &Service{repo: repo, children: children, now: time.Now}
}

func (s *Service) List(ctx context.Context, actor domainimmunization.Actor, childID string) (dtoimmunization.View, error) {
	state, err := s.load(ctx, actor, childID)
	if err != nil {
		return dtoimmunization.View{}, err
	}
	return state.view(dateOnly(s.now())), nil
}

func (s *Service) Record(ctx context.Context, userID, childID string, input dtoimmunization.RecordInput) ([]dtoimmunization.RecordView, error) {
	state, err := s.load(ctx, domainimmunization.Actor{UserID: userID}, childID)
	if err != nil {
		return nil, err
	}
	given, err := validateInput(input.UpdateInput, state.birth, dateOnly(s.now()))
	if err != nil {
		return nil, err
	}
	records := state.newRecords(input, given)
	if len(records) == 0 {
		return nil, domainimmunization.ErrInvalid
	}
	choices := make(map[string]string, len(records))
	for i := range records {
		records[i].Place, records[i].Note = input.Place, input.Note
		choices[records[i].VaccineCode] = records[i].SeriesCode
	}
	created, err := s.repo.CreateRecords(ctx, userID, childID, records, choices)
	if err != nil {
		return nil, err
	}
	out := make([]dtoimmunization.RecordView, 0, len(created))
	for _, record := range created {
		out = append(out, recordView(record))
	}
	return out, nil
}

func (s *Service) Update(ctx context.Context, userID, childID, recordID string, input dtoimmunization.UpdateInput) (dtoimmunization.RecordView, error) {
	child, err := s.children.FindChild(ctx, domainimmunization.Actor{UserID: userID}, childID)
	if err != nil {
		return dtoimmunization.RecordView{}, err
	}
	records, _, err := s.repo.ChildState(ctx, childID)
	if err != nil {
		return dtoimmunization.RecordView{}, err
	}
	for _, record := range records {
		if record.ID == recordID {
			return s.updateRecord(ctx, userID, childID, record, records, child.BirthDate, input)
		}
	}
	return dtoimmunization.RecordView{}, domainimmunization.ErrNotFound
}

func (s *Service) updateRecord(ctx context.Context, userID, childID string, record domainimmunization.Record, records []domainimmunization.Record, birth time.Time, input dtoimmunization.UpdateInput) (dtoimmunization.RecordView, error) {
	given, err := validateInput(input, dateOnly(birth), dateOnly(s.now()))
	record.GivenOn = given
	if err != nil || !inSeriesOrder(record, records) {
		return dtoimmunization.RecordView{}, domainimmunization.ErrInvalid
	}
	updated, err := s.repo.UpdateRecord(ctx, userID, childID, record.ID, given, input.Place, input.Note)
	if err != nil {
		return dtoimmunization.RecordView{}, err
	}
	return recordView(updated), nil
}

func (s *Service) Delete(ctx context.Context, userID, childID, recordID string) error {
	return s.repo.DeleteRecord(ctx, userID, childID, recordID)
}

func (s *Service) load(ctx context.Context, actor domainimmunization.Actor, childID string) (childState, error) {
	child, err := s.children.FindChild(ctx, actor, childID)
	if err != nil {
		return childState{}, err
	}
	catalog, err := s.repo.ActiveCatalog(ctx)
	if err != nil {
		return childState{}, err
	}
	records, choices, err := s.repo.ChildState(ctx, childID)
	return childState{birth: dateOnly(child.BirthDate), catalog: catalog, records: records, choices: choices}, err
}

func validateInput(input dtoimmunization.UpdateInput, birth, today time.Time) (time.Time, error) {
	given, err := time.Parse(time.DateOnly, input.GivenOn)
	if err != nil || given.Before(birth) || given.After(today) || !validPlace(input.Place) {
		return time.Time{}, domainimmunization.ErrInvalid
	}
	if input.Note != nil && (utf8.RuneCountInString(*input.Note) > 200 || strings.ContainsRune(*input.Note, '\x00')) {
		return time.Time{}, domainimmunization.ErrInvalid
	}
	return given, nil
}

func validPlace(place *string) bool {
	if place == nil {
		return true
	}
	switch *place {
	case "posyandu", "puskesmas", "klinik", "rumah_sakit", "lainnya":
		return true
	default:
		return false
	}
}

func dateOnly(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func recordView(record domainimmunization.Record) dtoimmunization.RecordView {
	return dtoimmunization.RecordView{
		ID: record.ID, ChildID: record.ChildID, VaccineCode: record.VaccineCode, SeriesCode: record.SeriesCode,
		DoseNumber: record.DoseNumber, Occurrence: record.Occurrence, GivenOn: record.GivenOn.Format(time.DateOnly),
		Place: record.Place, Note: record.Note, CombinationCode: record.CombinationCode,
		CreatedBy: record.CreatedBy, UpdatedBy: record.UpdatedBy,
	}
}
