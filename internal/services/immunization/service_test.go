package immunization

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	domainimmunization "growth-tracker/internal/domain/immunization"
	dtoimmunization "growth-tracker/internal/dto/immunization"
)

const childID = "child"
const userID = "member"

type memoryRepository struct {
	child   domainchild.Child
	catalog domainimmunization.Catalog
	records []domainimmunization.Record
	choices map[string]string
}

func (r *memoryRepository) FindChild(context.Context, domainimmunization.Actor, string) (domainchild.Child, error) {
	return r.child, nil
}

func (r *memoryRepository) ActiveCatalog(context.Context) (domainimmunization.Catalog, error) {
	return r.catalog, nil
}

func (r *memoryRepository) ChildState(context.Context, string) ([]domainimmunization.Record, map[string]string, error) {
	return r.records, r.choices, nil
}

func (r *memoryRepository) CreateRecords(_ context.Context, _, _ string, records []domainimmunization.Record, choices map[string]string) ([]domainimmunization.Record, error) {
	for k, v := range choices {
		r.choices[k] = v
	}
	r.records = append(r.records, records...)
	return records, nil
}

func (r *memoryRepository) UpdateRecord(_ context.Context, _, _, id string, given time.Time, place, note *string) (domainimmunization.Record, error) {
	for i := range r.records {
		if r.records[i].ID == id {
			r.records[i].GivenOn, r.records[i].Place, r.records[i].Note = given, place, note
			return r.records[i], nil
		}
	}
	return domainimmunization.Record{}, domainimmunization.ErrNotFound
}

func (*memoryRepository) DeleteRecord(context.Context, string, string, string) error {
	return nil
}

func TestCombinationRecordsOnlyNextDueComponentDoses(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	for _, code := range []string{"hb", "dtp", "hib"} {
		repo.addSeries(code, "default", "default", ageDose(1, 0, domainimmunization.Day), ageDose(2, 2, domainimmunization.Month))
	}
	repo.catalog.Combinations = []domainimmunization.Combination{{Code: "pentavalen", Components: []string{"hb", "dtp", "hib"}}}
	mark(t, svc, "2024-01-01", "hb", "", 1, 0)
	input := dtoimmunization.RecordInput{UpdateInput: dateInput("2024-03-01"), CombinationCode: "pentavalen"}
	records, err := svc.Record(t.Context(), userID, childID, input)
	if err != nil || len(records) != 3 {
		t.Fatalf("combination records = %+v, %v", records, err)
	}
	for _, record := range records {
		want := 1
		if record.VaccineCode == "hb" {
			want = 2
		}
		if record.DoseNumber != want || record.CombinationCode == nil || *record.CombinationCode != "pentavalen" {
			t.Errorf("record = %+v, want dose %d with combination code", record, want)
		}
	}
	if len(repo.records) != 4 {
		t.Fatalf("records = %+v, want 4", repo.records)
	}
}

func TestCombinationSkipsCompletedComponents(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	repo.addSeries("hb", "default", "default", ageDose(1, 0, domainimmunization.Day))
	repo.addSeries("hib", "default", "default", ageDose(1, 2, domainimmunization.Month))
	repo.catalog.Combinations = []domainimmunization.Combination{{Code: "combo", Components: []string{"hb", "hib"}}}
	mark(t, svc, "2024-01-01", "hb", "", 1, 0)
	input := dtoimmunization.RecordInput{UpdateInput: dateInput("2024-03-01"), CombinationCode: "combo"}
	records, err := svc.Record(t.Context(), userID, childID, input)
	if err != nil || len(records) != 1 || records[0].VaccineCode != "hib" {
		t.Fatalf("combination records = %+v, %v", records, err)
	}
	_, err = svc.Record(t.Context(), userID, childID, input)
	checkInvalid(t, err)
}

func TestRecordRejectsInvalidDates(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	repo.addSeries("rv", "default", "default", ageDose(1, 0, domainimmunization.Day), intervalDose(2, 1))
	mark(t, svc, "2024-02-01", "rv", "", 1, 0)
	for _, given := range []string{"2023-12-31", "2024-05-02", "2024-01-31"} {
		t.Run(given, func(t *testing.T) {
			_, err := svc.Record(t.Context(), userID, childID, doseInput(given, "rv", "", 2, 0))
			checkInvalid(t, err)
		})
	}
}

func TestUpdateRejectsDatesThatReverseSeriesOrder(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	repo.addSeries("rv", "default", "default", ageDose(1, 0, domainimmunization.Day), intervalDose(2, 1))
	mark(t, svc, "2024-02-01", "rv", "", 1, 0)
	mark(t, svc, "2024-03-01", "rv", "", 2, 0)
	repo.records[0].ID, repo.records[1].ID = "first", "second"
	_, err := svc.Update(t.Context(), userID, childID, "second", dateInput("2024-01-31"))
	checkInvalid(t, err)
	_, err = svc.Update(t.Context(), userID, childID, "first", dateInput("2024-03-02"))
	checkInvalid(t, err)
}

func TestAlternativeGroupMarksOtherVaccineNotNeeded(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	for _, code := range []string{"mr", "mmr"} {
		repo.addSeries(code, "default", "default", ageDose(1, 0, domainimmunization.Day))
		repo.catalog.Vaccines[len(repo.catalog.Vaccines)-1].AlternativeGroup = "mr-mmr"
	}
	mark(t, svc, "2024-02-01", "mmr", "", 1, 0)
	view := list(t, svc)
	if dose := findDose(t, view, "mr", 1, 1); dose.Status != domainimmunization.NotNeeded {
		t.Fatalf("MR status = %q", dose.Status)
	}
}

func TestProductSeriesDefaultsAndPersistsChoice(t *testing.T) {
	for _, requested := range []string{"", "rv1", "rv5"} {
		t.Run("choice="+requested, func(t *testing.T) {
			repo, svc := fixture(t, "2024-01-01", "2024-05-01")
			repo.addSeries("rv", "default", "default", ageDose(1, 0, domainimmunization.Day))
			repo.addSeries("rv", "rv1", "product", ageDose(1, 0, domainimmunization.Day))
			repo.addSeries("rv", "rv5", "product", ageDose(1, 0, domainimmunization.Day), intervalDose(2, 1))
			want := requested
			if want == "" {
				want = "default"
			}
			mark(t, svc, "2024-02-01", "rv", requested, 1, 0)
			dose := findDose(t, list(t, svc), "rv", 1, 1)
			if repo.choices["rv"] != want || dose.SeriesCode != want {
				t.Fatalf("choice = %v, dose = %+v, want %q", repo.choices, dose, want)
			}
		})
	}
}

func TestHPVSeriesUsesAgeWhenFirstDoseWasGiven(t *testing.T) {
	for _, tc := range []struct{ given, want string }{{"2023-01-01", "2-dose"}, {"2025-01-01", "3-dose"}} {
		t.Run(tc.want, func(t *testing.T) {
			repo, svc := fixture(t, "2010-01-01", "2026-01-01")
			repo.addSeries("hpv", "2-dose", "age_at_first_dose", ageDose(1, 9, domainimmunization.Year), intervalDose(2, 1))
			repo.addSeries("hpv", "3-dose", "age_at_first_dose", ageDose(1, 15, domainimmunization.Year), intervalDose(2, 1), intervalDose(3, 1))
			catalog := &repo.catalog
			catalog.Series[0].MinAge = duration(9, domainimmunization.Year)
			catalog.Series[0].MaxAge = duration(15, domainimmunization.Year)
			catalog.Series[1].MinAge = duration(15, domainimmunization.Year)
			mark(t, svc, tc.given, "hpv", "", 1, 0)
			if got := repo.choices["hpv"]; got != tc.want {
				t.Fatalf("HPV series = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInfluenzaRepeatDependsOnLastOccurrence(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2025-06-01")
	repeat := domainimmunization.Dose{DoseNumber: 2, Timing: domainimmunization.Timing{
		Kind: "repeat", AfterDose: 1, Every: *duration(1, domainimmunization.Year),
	}}
	repo.addSeries("influenza", "default", "default", ageDose(1, 0, domainimmunization.Day), repeat)
	pending := findDose(t, list(t, svc), "influenza", 2, 1)
	if pending.DueOn != nil || pending.AwaitingDose != 1 || pending.Status != domainimmunization.NotYet {
		t.Fatalf("repeat without starter dose = %+v", pending)
	}
	mark(t, svc, "2024-01-01", "influenza", "", 1, 0)
	mark(t, svc, "2025-01-15", "influenza", "", 2, 1)
	next := findDose(t, list(t, svc), "influenza", 2, 2)
	if next.DueOn == nil || *next.DueOn != "2026-01-15" || next.Status != domainimmunization.NotYet {
		t.Fatalf("next repeat = %+v, want due on 2026-01-15", next)
	}
}

func TestOptionalDoseWaitsAndStaysOutOfNext(t *testing.T) {
	repo, svc := fixture(t, "2020-01-01", "2026-01-01")
	optional := domainimmunization.Dose{DoseNumber: 2, LateAfter: duration(1, domainimmunization.Day), MaxAge: duration(1, domainimmunization.Year)}
	repo.addSeries("varicella", "sinovax", "product", ageDose(1, 12, domainimmunization.Month), optional)
	view := list(t, svc)
	if dose := findDose(t, view, "varicella", 2, 1); dose.Status != domainimmunization.NotYet || dose.AwaitingDose != 1 {
		t.Fatalf("optional dose without earlier dose = %+v", dose)
	}
	mark(t, svc, "2021-01-01", "varicella", "sinovax", 1, 0)
	view = list(t, svc)
	if dose := findDose(t, view, "varicella", 2, 1); dose.Status != domainimmunization.Due || dose.DueOn != nil {
		t.Fatalf("optional dose with earlier dose = %+v", dose)
	}
	if len(view.Next) != 0 {
		t.Fatalf("next = %+v, want empty", view.Next)
	}
}

func TestBandsOrderDosesByDueDate(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-01-01")
	repo.addSeries("z", "default", "default", ageDose(1, 2, domainimmunization.Month),
		ageDose(2, 4, domainimmunization.Month), domainimmunization.Dose{DoseNumber: 3})
	repo.addSeries("a", "default", "default", ageDose(1, 3, domainimmunization.Month),
		ageDose(2, 4, domainimmunization.Month), domainimmunization.Dose{DoseNumber: 3})

	bands := list(t, svc).Bands
	if len(bands) != 2 || bands[0].Label != "1–<12 bulan" || bands[1].Label != "Dosis lanjutan" {
		t.Fatalf("unexpected bands: %+v", bands)
	}
	wants := [][]string{{"z1", "a1", "z2", "a2"}, {"z3", "a3"}}
	for i, band := range bands {
		got := make([]string, 0, len(band.Doses))
		for _, dose := range band.Doses {
			got = append(got, dose.VaccineCode+strconv.Itoa(dose.DoseNumber))
		}
		if !slices.Equal(got, wants[i]) {
			t.Errorf("%s doses = %v, want %v", band.Label, got, wants[i])
		}
	}
}

func TestNextPrioritizesLateThenDueThenDatedUpcoming(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-03-01")
	late := ageDose(1, 20, domainimmunization.Day)
	late.LateAfter = duration(10, domainimmunization.Day)
	repo.addSeries("due", "default", "default", ageDose(1, 55, domainimmunization.Day))
	repo.addSeries("late", "default", "default", late)
	repo.addSeries("far", "default", "default", ageDose(1, 100, domainimmunization.Day))
	repo.addSeries("soon", "default", "default", ageDose(1, 75, domainimmunization.Day))
	assertNext(t, list(t, svc), "late", "due")
	mark(t, svc, "2024-03-01", "late", "", 1, 0)
	assertNext(t, list(t, svc), "due", "soon")
}

func assertNext(t *testing.T, view dtoimmunization.View, want ...string) {
	t.Helper()
	got := make([]string, 0, len(view.Next))
	for _, dose := range view.Next {
		got = append(got, dose.VaccineCode)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("next = %v, want %v", got, want)
	}
}

func fixture(t *testing.T, born, today string) (*memoryRepository, *Service) {
	t.Helper()
	repo := &memoryRepository{
		child: domainchild.Child{ID: childID, BirthDate: parseTestDate(t, born)}, choices: make(map[string]string),
	}
	svc := NewService(repo, repo)
	clock := parseTestDate(t, today)
	svc.now = func() time.Time { return clock }
	return repo, svc
}

func (r *memoryRepository) addSeries(vaccine, code, selector string, doses ...domainimmunization.Dose) {
	if !slices.ContainsFunc(r.catalog.Vaccines, func(v domainimmunization.Vaccine) bool { return v.Code == vaccine }) {
		r.catalog.Vaccines = append(r.catalog.Vaccines, domainimmunization.Vaccine{Code: vaccine, Name: vaccine})
	}
	r.catalog.Series = append(r.catalog.Series, domainimmunization.Series{VaccineCode: vaccine, Code: code, Selector: selector})
	for _, dose := range doses {
		dose.VaccineCode, dose.SeriesCode = vaccine, code
		r.catalog.Doses = append(r.catalog.Doses, dose)
	}
}

func ageDose(dose, age int, unit domainimmunization.Unit) domainimmunization.Dose {
	return domainimmunization.Dose{DoseNumber: dose, Timing: domainimmunization.Timing{Kind: "age", Recommended: *duration(age, unit)}}
}

func intervalDose(dose, prior int) domainimmunization.Dose {
	return domainimmunization.Dose{DoseNumber: dose, Timing: domainimmunization.Timing{
		Kind: "interval", AfterDose: prior, Interval: *duration(4, domainimmunization.Week),
	}}
}

func duration(value int, unit domainimmunization.Unit) *domainimmunization.Duration {
	return &domainimmunization.Duration{Value: value, Unit: unit}
}

func parseTestDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func dateInput(given string) dtoimmunization.UpdateInput {
	return dtoimmunization.UpdateInput{GivenOn: given}
}

func doseInput(given, vaccine, series string, dose, occurrence int) dtoimmunization.RecordInput {
	return dtoimmunization.RecordInput{
		UpdateInput: dateInput(given), VaccineCode: vaccine, SeriesCode: series, DoseNumber: &dose, Occurrence: occurrence,
	}
}

func mark(t *testing.T, svc *Service, given, vaccine, series string, dose, occurrence int) {
	t.Helper()
	records, err := svc.Record(t.Context(), userID, childID, doseInput(given, vaccine, series, dose, occurrence))
	if err != nil || len(records) != 1 || records[0].DoseNumber != dose {
		t.Fatalf("record %s-%d = %+v, %v", vaccine, dose, records, err)
	}
}

func list(t *testing.T, svc *Service) dtoimmunization.View {
	t.Helper()
	view, err := svc.List(t.Context(), domainimmunization.Actor{UserID: userID}, childID)
	if err != nil {
		t.Fatal(err)
	}
	return view
}

func findDose(t *testing.T, view dtoimmunization.View, code string, number, occurrence int) dtoimmunization.DoseView {
	t.Helper()
	for _, band := range view.Bands {
		for _, dose := range band.Doses {
			if dose.VaccineCode == code && dose.DoseNumber == number && dose.Occurrence == occurrence {
				return dose
			}
		}
	}
	t.Fatalf("missing %s dose %d occurrence %d", code, number, occurrence)
	return dtoimmunization.DoseView{}
}

func checkInvalid(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, domainimmunization.ErrInvalid) {
		t.Fatalf("error = %v, want ErrInvalid", err)
	}
}

func TestAwaitingTimedDoseUsesItsAgeLimit(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-06-01")
	limited := intervalDose(2, 1)
	limited.MaxAge = duration(4, domainimmunization.Month)
	repo.addSeries("rv", "default", "default", ageDose(1, 0, domainimmunization.Day), limited)
	dose := findDose(t, list(t, svc), "rv", 2, 1)
	if dose.Status != domainimmunization.PastLimit || dose.DueOn != nil {
		t.Fatalf("timed dose after age limit = %+v", dose)
	}
}

func TestProductPreviewRequiresChoiceAndStaysOutOfNext(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-03-01")
	repo.addSeries("rotavirus", "rv1", "product", ageDose(1, 6, domainimmunization.Week))
	repo.addSeries("rotavirus", "rv5", "product", ageDose(1, 6, domainimmunization.Week))
	view := list(t, svc)
	if dose := findDose(t, view, "rotavirus", 1, 1); !dose.RequiresSeriesChoice || len(view.Next) != 0 {
		t.Fatalf("product preview = %+v, next = %+v", dose, view.Next)
	}
}

func TestHeksavalenUsesCatalogProductSeries(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-05-01")
	repo.addSeries("ipv", "default", "default", ageDose(1, 4, domainimmunization.Month))
	repo.addSeries("ipv", "dtpa-2-4-6", "product", ageDose(1, 2, domainimmunization.Month))
	repo.catalog.Combinations = []domainimmunization.Combination{{Code: "heksavalen", Components: []string{"ipv"}}}
	input := dtoimmunization.RecordInput{UpdateInput: dateInput("2024-03-01"), CombinationCode: "heksavalen"}
	records, err := svc.Record(t.Context(), userID, childID, input)
	if err != nil || len(records) != 1 || records[0].SeriesCode != "dtpa-2-4-6" {
		t.Fatalf("heksavalen = %+v, %v", records, err)
	}
}

func TestMMRVRequiresVaricellaProductChoice(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2025-03-01")
	dose := ageDose(1, 12, domainimmunization.Month)
	repo.addSeries("mr-mmr", "default", "default", dose)
	repo.addSeries("varicella", "bf", "product", dose)
	repo.addSeries("varicella", "msd", "product", dose)
	repo.catalog.Combinations = []domainimmunization.Combination{{Code: "mmrv", Components: []string{"mr-mmr", "varicella"}}}
	input := dtoimmunization.RecordInput{UpdateInput: dateInput("2025-01-01"), CombinationCode: "mmrv"}
	_, err := svc.Record(t.Context(), userID, childID, input)
	checkInvalid(t, err)
	input.SeriesCode = "msd"
	records, err := svc.Record(t.Context(), userID, childID, input)
	if err != nil || len(records) != 2 || repo.choices["varicella"] != "msd" {
		t.Fatalf("MMRV = %+v, %v, choices = %v", records, err, repo.choices)
	}
}

func TestCombinationRejectsOutOfOrderComponentWithoutRecordingOthers(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-06-01")
	repo.addSeries("hb", "default", "default", ageDose(1, 0, domainimmunization.Day), ageDose(2, 2, domainimmunization.Month))
	repo.addSeries("dtp", "default", "default", ageDose(1, 2, domainimmunization.Month))
	repo.catalog.Combinations = []domainimmunization.Combination{{Code: "pentavalen", Components: []string{"dtp", "hb"}}}
	mark(t, svc, "2024-05-01", "hb", "", 1, 0)
	input := dtoimmunization.RecordInput{UpdateInput: dateInput("2024-04-01"), CombinationCode: "pentavalen"}
	_, err := svc.Record(t.Context(), userID, childID, input)
	checkInvalid(t, err)
	if len(repo.records) != 1 {
		t.Fatalf("records = %+v, want only existing HB dose", repo.records)
	}
}

func hpvFixture(t *testing.T, today string) (*memoryRepository, *Service) {
	t.Helper()
	repo, svc := fixture(t, "2010-01-01", today)
	repo.addSeries("hpv", "2-dose", "age_at_first_dose", ageDose(1, 9, domainimmunization.Year), intervalDose(2, 1))
	repo.addSeries("hpv", "3-dose-a", "age_at_first_dose", ageDose(1, 15, domainimmunization.Year), intervalDose(2, 1), intervalDose(3, 1))
	repo.addSeries("hpv", "3-dose-b", "age_at_first_dose", ageDose(1, 15, domainimmunization.Year), intervalDose(2, 1), intervalDose(3, 1))
	series := repo.catalog.Series
	series[0].MinAge, series[0].MaxAge = duration(9, domainimmunization.Year), duration(15, domainimmunization.Year)
	series[1].MinAge, series[2].MinAge = duration(15, domainimmunization.Year), duration(15, domainimmunization.Year)
	return repo, svc
}

func TestYoungInfantPreviewsTheEarliestAgeSeries(t *testing.T) {
	repo, svc := fixture(t, "2024-01-01", "2024-03-01")
	repo.addSeries("flu", "9-plus", "age_at_first_dose", ageDose(1, 9, domainimmunization.Year))
	repo.addSeries("flu", "default", "age_at_first_dose", ageDose(1, 6, domainimmunization.Month))
	repo.catalog.Series[0].MinAge = duration(9, domainimmunization.Year)
	repo.catalog.Series[1].MinAge, repo.catalog.Series[1].MaxAge = duration(6, domainimmunization.Month), duration(9, domainimmunization.Year)
	if dose := findDose(t, list(t, svc), "flu", 1, 1); dose.SeriesCode != "default" {
		t.Fatalf("flu preview series = %q, want default", dose.SeriesCode)
	}
}

func TestOverlappingAgeSeriesRequireAChoice(t *testing.T) {
	repo, svc := hpvFixture(t, "2026-01-01")
	if dose := findDose(t, list(t, svc), "hpv", 1, 1); !dose.RequiresSeriesChoice {
		t.Fatalf("HPV at 16 = %+v, want a required series choice", dose)
	}
	_, err := svc.Record(t.Context(), userID, childID, doseInput("2025-06-01", "hpv", "", 1, 0))
	checkInvalid(t, err)
	mark(t, svc, "2025-06-01", "hpv", "3-dose-b", 1, 0)
	if repo.choices["hpv"] != "3-dose-b" {
		t.Fatalf("HPV series = %q, want 3-dose-b", repo.choices["hpv"])
	}
}

func TestUpdateRejectsFirstDoseDateOutsideItsAgeSeries(t *testing.T) {
	repo, svc := hpvFixture(t, "2026-01-01")
	mark(t, svc, "2023-01-01", "hpv", "", 1, 0)
	repo.records[0].ID = "first"
	_, err := svc.Update(t.Context(), userID, childID, "first", dateInput("2025-06-01"))
	checkInvalid(t, err)
	if _, err := svc.Update(t.Context(), userID, childID, "first", dateInput("2024-06-01")); err != nil {
		t.Fatalf("in-range update = %v", err)
	}
}
