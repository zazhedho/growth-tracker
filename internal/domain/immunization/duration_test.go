package immunization

import (
	"testing"
	"time"
)

func TestDurationAddToUsesIDAIDays(t *testing.T) {
	tests := []struct {
		start    string
		duration Duration
		want     string
	}{
		{"2026-01-31", Duration{Value: 1, Unit: Month}, "2026-03-02"},
		{"2026-01-01", Duration{Value: 2, Unit: Month}, "2026-03-02"},
		{"2024-02-29", Duration{Value: 1, Unit: Year}, "2025-02-28"},
		{"2026-01-01", Duration{Value: 6, Unit: Week}, "2026-02-12"},
	}
	for _, tt := range tests {
		t.Run(tt.start+"/"+string(tt.duration.Unit), func(t *testing.T) {
			got := tt.duration.AddTo(testDate(t, tt.start))
			if want := testDate(t, tt.want); !got.Equal(want) {
				t.Errorf("AddTo() = %v, want %v", got, want)
			}
		})
	}
}

func testDate(t *testing.T, value string) time.Time {
	t.Helper()
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		t.Fatal(err)
	}
	return date
}
