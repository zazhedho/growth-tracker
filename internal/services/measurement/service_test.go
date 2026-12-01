package measurement

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	domainmeasurement "growth-tracker/internal/domain/measurement"
	dtomeasurement "growth-tracker/internal/dto/measurement"
)

type childFinderDouble struct {
	actor   domainmeasurement.Actor
	childID string
	child   domainchild.Child
	err     error
}

func (f *childFinderDouble) FindChild(_ context.Context, actor domainmeasurement.Actor, childID string) (domainchild.Child, error) {
	f.actor, f.childID = actor, childID
	return f.child, f.err
}

func TestSaveMeasurementRejectsInvalidInput(t *testing.T) {
	children := &childFinderDouble{child: domainchild.Child{BirthDate: time.Date(2024, 8, 1, 0, 0, 0, 0, time.UTC)}}
	svc := NewService(nil, children)
	weight, nan, excess := 3.15, math.NaN(), 60.01
	for _, tc := range []struct {
		name  string
		input dtomeasurement.SaveInput
	}{
		{"before birth", dtomeasurement.SaveInput{MeasuredOn: "2024-07-31", WeightKG: &weight}},
		{"no values", dtomeasurement.SaveInput{MeasuredOn: "2024-08-02"}},
		{"NaN", dtomeasurement.SaveInput{MeasuredOn: "2024-08-02", WeightKG: &nan}},
		{"over 60 kg", dtomeasurement.SaveInput{MeasuredOn: "2024-08-02", WeightKG: &excess}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.SaveMeasurement(t.Context(), "owner", "child", "", tc.input)
			if !errors.Is(err, domainmeasurement.ErrInvalid) {
				t.Fatalf("SaveMeasurement = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestSaveMeasurementChecksMembershipForAdmin(t *testing.T) {
	children := &childFinderDouble{err: domainmeasurement.ErrNotFound}
	admin := domainmeasurement.Actor{UserID: "admin", CanListAny: true}
	svc := NewService(nil, children)
	_, err := svc.SaveMeasurement(t.Context(), admin.UserID, "child", "", dtomeasurement.SaveInput{})
	if !errors.Is(err, domainmeasurement.ErrNotFound) {
		t.Fatalf("SaveMeasurement = %v, want ErrNotFound", err)
	}
	if children.actor != (domainmeasurement.Actor{UserID: admin.UserID}) || children.childID != "child" {
		t.Fatalf("FindChild got %+v, %q", children.actor, children.childID)
	}
}
