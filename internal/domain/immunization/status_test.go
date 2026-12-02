package immunization

import "testing"

func TestStatusBoundaries(t *testing.T) {
	birth := testDate(t, "2026-01-10")
	dose := Dose{
		Timing:    Timing{Kind: "age", Recommended: Duration{Value: 2, Unit: Month}},
		LateAfter: &Duration{Value: 1, Unit: Month},
		MaxAge:    &Duration{Value: 12, Unit: Month},
	}
	due, hasDue := DueDate(dose, birth, nil, nil)
	if want := testDate(t, "2026-03-11"); !hasDue || !due.Equal(want) {
		t.Fatalf("DueDate() = (%v, %t), want (%v, true)", due, hasDue, want)
	}
	tests := []struct {
		name     string
		today    string
		recorded bool
		want     Status
	}{
		{"before_due", "2026-03-10", false, NotYet},
		{"on_due", "2026-03-11", false, Due},
		{"last_optimal_day", "2026-04-09", false, Due},
		{"first_late_day", "2026-04-10", false, Late},
		{"last_eligible_day", "2027-01-04", false, Late},
		{"on_max_age", "2027-01-05", false, PastLimit},
		{"recorded", "2027-01-05", true, Done},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := StatusOf(dose, birth, testDate(t, tt.today), due, hasDue, tt.recorded); got != tt.want {
				t.Errorf("StatusOf() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatusWithoutLateAfterStaysDueUntilMax(t *testing.T) {
	birth := testDate(t, "2026-01-10")
	dose := Dose{
		Timing: Timing{Kind: "age", Recommended: Duration{Value: 2, Unit: Month}},
		MaxAge: &Duration{Value: 12, Unit: Month},
	}
	due, hasDue := DueDate(dose, birth, nil, nil)
	if got := StatusOf(dose, birth, testDate(t, "2027-01-04"), due, hasDue, false); got != Due {
		t.Errorf("StatusOf() before max age = %q, want %q", got, Due)
	}
	if got := StatusOf(dose, birth, testDate(t, "2027-01-05"), due, hasDue, false); got != PastLimit {
		t.Errorf("StatusOf() at max age = %q, want %q", got, PastLimit)
	}
}

func TestStatusWithoutMaxNeverPastLimit(t *testing.T) {
	birth := testDate(t, "2026-01-10")
	dose := Dose{
		Timing:    Timing{Kind: "age", Recommended: Duration{Value: 2, Unit: Month}},
		LateAfter: &Duration{Value: 1, Unit: Month},
	}
	due, hasDue := DueDate(dose, birth, nil, nil)
	if got := StatusOf(dose, birth, testDate(t, "2036-01-10"), due, hasDue, false); got != Late {
		t.Errorf("StatusOf() = %q, want %q", got, Late)
	}
}

func TestIntervalDoseWaitsForEarlierDose(t *testing.T) {
	birth := testDate(t, "2026-01-10")
	dose := Dose{
		Timing:    Timing{Kind: "interval", AfterDose: 1, Interval: Duration{Value: 1, Unit: Month}},
		LateAfter: &Duration{Value: 1, Unit: Month},
		MaxAge:    &Duration{Value: 12, Unit: Month},
	}
	due, hasDue := DueDate(dose, birth, nil, nil)
	if hasDue {
		t.Errorf("DueDate() = (%v, true), want no due date", due)
	}
	if got := StatusOf(dose, birth, testDate(t, "2027-01-04"), due, hasDue, false); got != NotYet {
		t.Errorf("StatusOf() = %q, want %q", got, NotYet)
	}
}

func TestRepeatDueFromLastOccurrence(t *testing.T) {
	birth := testDate(t, "2024-01-01")
	lastOccurrence := testDate(t, "2024-02-29")
	dose := Dose{
		Timing: Timing{
			Kind:        "repeat",
			Recommended: Duration{Value: 1, Unit: Month},
			Every:       Duration{Value: 1, Unit: Year},
		},
	}
	due, hasDue := DueDate(dose, birth, nil, &lastOccurrence)
	if want := testDate(t, "2025-02-28"); !hasDue || !due.Equal(want) {
		t.Errorf("DueDate() = (%v, %t), want (%v, true)", due, hasDue, want)
	}
}

func TestIntervalDoseAwaitingEarlierDoseStillPassesItsAgeLimit(t *testing.T) {
	birth := testDate(t, "2026-01-10")
	dose := Dose{
		Timing: Timing{Kind: "interval", Interval: Duration{Value: 4, Unit: Week}, AfterDose: 1},
		MaxAge: &Duration{Value: 24, Unit: Week},
	}
	due, hasDue := DueDate(dose, birth, nil, nil)
	if got := StatusOf(dose, birth, testDate(t, "2026-06-27"), due, hasDue, false); got != PastLimit {
		t.Errorf("StatusOf() = %q, want %q once the age limit has passed", got, PastLimit)
	}
	if got := StatusOf(dose, birth, testDate(t, "2026-06-26"), due, hasDue, false); got != NotYet {
		t.Errorf("StatusOf() = %q, want %q before the age limit", got, NotYet)
	}
}
