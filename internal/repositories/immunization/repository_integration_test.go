package immunization

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	domainimmunization "growth-tracker/internal/domain/immunization"
	"growth-tracker/internal/testutil/pgtest"
)

const (
	memberID = "11111111-1111-1111-1111-111111111111"
	adminID  = "22222222-2222-2222-2222-222222222222"
	childID  = "33333333-3333-3333-3333-333333333333"
)

func TestActiveCatalogMatchesSeed(t *testing.T) {
	repo := NewRepository(pgtest.Open(t))
	catalog, err := repo.ActiveCatalog(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if catalog.Schedule.Code != "idai-2027" || len(catalog.Vaccines) != 16 ||
		len(catalog.Series) != 29 || len(catalog.Doses) != 87 || len(catalog.Combinations) != 3 {
		t.Fatalf("catalog = %s, %d vaccines, %d series, %d doses, %d combinations",
			catalog.Schedule.Code, len(catalog.Vaccines), len(catalog.Series), len(catalog.Doses), len(catalog.Combinations))
	}
	components := 0
	for _, combo := range catalog.Combinations {
		components += len(combo.Components)
	}
	if components != 9 {
		t.Fatalf("combination components = %d, want 9", components)
	}
}

func TestActiveCatalogUsesDPTLabels(t *testing.T) {
	catalog, err := NewRepository(pgtest.Open(t)).ActiveCatalog(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	const wantName = "DPT / Td / Tdap"
	if !slices.ContainsFunc(catalog.Vaccines, func(vaccine domainimmunization.Vaccine) bool {
		return vaccine.Code == "dtp" && vaccine.Name == wantName
	}) {
		t.Errorf("dtp vaccine missing display name %q", wantName)
	}
	if !slices.ContainsFunc(catalog.Series, func(series domainimmunization.Series) bool {
		return series.VaccineCode == "dtp" && series.Code == "default" && series.Label == wantName
	}) {
		t.Errorf("dtp/default series missing display label %q", wantName)
	}
	labels := make(map[string][]string)
	for _, dose := range catalog.Doses {
		if strings.HasPrefix(dose.Label, "DTP-") {
			t.Errorf("%s/%s has old dose label %q", dose.VaccineCode, dose.SeriesCode, dose.Label)
		}
		if dose.VaccineCode == "dtp" {
			labels[dose.SeriesCode] = append(labels[dose.SeriesCode], dose.Label)
		}
	}
	want := []string{"DPT-1", "DPT-2", "DPT-3", "DPT-4 (booster)", "DPT-5 (booster)", "Td/Tdap (booster)"}
	for _, series := range []string{"default", "dtpa-2-4-6"} {
		if got := labels[series]; !slices.Equal(got, want) {
			t.Errorf("dtp/%s dose labels = %v, want %v", series, got, want)
		}
	}
}

func TestActiveCatalogKeepsEmptyCutoffsNil(t *testing.T) {
	catalog, err := NewRepository(pgtest.Open(t)).ActiveCatalog(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, dose := range catalog.Doses {
		if dose.VaccineCode == "influenza" && dose.SeriesCode == "default" && dose.DoseNumber == 1 {
			if dose.MaxAge != nil || dose.LateAfter != nil {
				t.Fatalf("Flu-1 cutoffs = %+v, %+v; want nil for NULL columns", dose.MaxAge, dose.LateAfter)
			}
		}
	}
	for _, series := range catalog.Series {
		if series.VaccineCode == "influenza" && series.Code == "9-plus" && series.MaxAge != nil {
			t.Fatalf("influenza 9-plus max age = %+v, want nil", series.MaxAge)
		}
	}
}

func TestMemberRecordLifecycle(t *testing.T) {
	repo := seededRepository(t)
	ctx := t.Context()
	record := createHB(t, repo)
	records, choices, err := repo.ChildState(ctx, childID)
	if err != nil || len(records) != 1 || records[0].ID != record.ID || choices["hb"] != "default" {
		t.Fatalf("state = %+v, %v, %v", records, choices, err)
	}
	updated, err := repo.UpdateRecord(ctx, memberID, childID, record.ID, givenDate().AddDate(0, 0, 1), nil, nil)
	if err != nil || !updated.GivenOn.Equal(givenDate().AddDate(0, 0, 1)) || updated.CreatedBy != memberID {
		t.Fatalf("update = %+v, %v", updated, err)
	}
	if err := repo.DeleteRecord(ctx, memberID, childID, record.ID); err != nil {
		t.Fatal(err)
	}
	assertEmptyState(t, repo)
}

func TestReadAnyDoesNotAllowRecordWrites(t *testing.T) {
	repo := seededRepository(t)
	ctx := t.Context()
	record := createHB(t, repo)
	_, err := repo.FindChild(ctx, domainimmunization.Actor{UserID: adminID}, childID)
	wantError(t, err, domainimmunization.ErrNotFound)
	if _, err := repo.FindChild(ctx, domainimmunization.Actor{UserID: adminID, CanListAny: true}, childID); err != nil {
		t.Fatal(err)
	}
	_, err = repo.CreateRecords(ctx, adminID, childID, []domainimmunization.Record{newRecord("dtp")}, nil)
	wantError(t, err, domainimmunization.ErrNotFound)
	_, err = repo.UpdateRecord(ctx, adminID, childID, record.ID, givenDate(), nil, nil)
	wantError(t, err, domainimmunization.ErrNotFound)
	wantError(t, repo.DeleteRecord(ctx, adminID, childID, record.ID), domainimmunization.ErrNotFound)
}

func TestDuplicateRecordIsInvalid(t *testing.T) {
	repo := seededRepository(t)
	createHB(t, repo)
	_, err := repo.CreateRecords(t.Context(), memberID, childID, []domainimmunization.Record{newRecord("hb")}, nil)
	wantError(t, err, domainimmunization.ErrInvalid)
}

func TestCombinationRollsBackRecordsAndSeries(t *testing.T) {
	repo := seededRepository(t)
	bad := newRecord("hib")
	place := "invalid"
	bad.Place = &place
	_, err := repo.CreateRecords(t.Context(), memberID, childID,
		[]domainimmunization.Record{newRecord("dtp"), bad}, map[string]string{"dtp": "default"})
	wantError(t, err, domainimmunization.ErrInvalid)
	assertEmptyState(t, repo)
}

func seededRepository(t *testing.T) *Repository {
	t.Helper()
	db := pgtest.Open(t)
	execFixture(t, db, `INSERT INTO users (id, name, email, password, role) VALUES
		(?, 'Member', 'member@example.test', 'unused', 'viewer'), (?, 'Admin', 'admin@example.test', 'unused', 'admin')`, memberID, adminID)
	execFixture(t, db, `INSERT INTO families (id, name) VALUES (?, 'Family')`, childID)
	execFixture(t, db, `INSERT INTO family_members (family_id, user_id, role) VALUES (?, ?, 'owner')`, childID, memberID)
	execFixture(t, db, `INSERT INTO children (id, family_id, name, birth_date, sex) VALUES (?, ?, 'Rara', '2024-01-01', 'F')`, childID, childID)
	return NewRepository(db)
}

func execFixture(t *testing.T, db *gorm.DB, query string, args ...any) {
	t.Helper()
	if err := db.Exec(query, args...).Error; err != nil {
		t.Fatal(err)
	}
}

func givenDate() time.Time {
	return time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)
}

func newRecord(code string) domainimmunization.Record {
	return domainimmunization.Record{VaccineCode: code, SeriesCode: "default", DoseNumber: 1, Occurrence: 1, GivenOn: givenDate()}
}

func createHB(t *testing.T, repo *Repository) domainimmunization.Record {
	t.Helper()
	records, err := repo.CreateRecords(t.Context(), memberID, childID,
		[]domainimmunization.Record{newRecord("hb")}, map[string]string{"hb": "default"})
	if err != nil || len(records) != 1 || records[0].ID == "" {
		t.Fatalf("create = %+v, %v", records, err)
	}
	return records[0]
}

func assertEmptyState(t *testing.T, repo *Repository) {
	t.Helper()
	records, choices, err := repo.ChildState(t.Context(), childID)
	if err != nil || len(records) != 0 || len(choices) != 0 {
		t.Fatalf("state = %+v, %v, %v, want empty", records, choices, err)
	}
}

func wantError(t *testing.T, got, want error) {
	t.Helper()
	if !errors.Is(got, want) {
		t.Fatalf("error = %v, want %v", got, want)
	}
}

func TestRecordWritesPreserveDoseOrder(t *testing.T) {
	repo := seededRepository(t)
	ctx := t.Context()
	first := createHB(t, repo)
	second := newRecord("hb")
	second.DoseNumber = 2
	second.GivenOn = first.GivenOn.AddDate(0, 0, -1)
	_, err := repo.CreateRecords(ctx, memberID, childID, []domainimmunization.Record{second}, nil)
	wantError(t, err, domainimmunization.ErrInvalid)

	second.GivenOn = first.GivenOn.AddDate(0, 0, 1)
	if _, err := repo.CreateRecords(ctx, memberID, childID, []domainimmunization.Record{second}, nil); err != nil {
		t.Fatal(err)
	}
	_, err = repo.UpdateRecord(ctx, memberID, childID, first.ID, second.GivenOn.AddDate(0, 0, 1), nil, nil)
	wantError(t, err, domainimmunization.ErrInvalid)
}
