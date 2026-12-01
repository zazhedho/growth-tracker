package child

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	domainchild "growth-tracker/internal/domain/child"
	dtochild "growth-tracker/internal/dto/child"
)

type repositoryDouble struct {
	actor    domainchild.Actor
	familyID string
	result   []domainchild.Child
}

func (r *repositoryDouble) ListChildren(_ context.Context, actor domainchild.Actor, familyID string) ([]domainchild.Child, error) {
	r.actor, r.familyID = actor, familyID
	return r.result, nil
}

func (*repositoryDouble) CreateChild(context.Context, string, domainchild.Child) (domainchild.Child, error) {
	return domainchild.Child{}, nil
}

func (*repositoryDouble) FindChild(context.Context, string, string) (domainchild.Child, error) {
	return domainchild.Child{}, nil
}

func TestListChildrenPassesActorAndFamilyID(t *testing.T) {
	for _, actor := range []domainchild.Actor{
		{UserID: "member"},
		{UserID: "admin", CanListAny: true},
	} {
		repo := &repositoryDouble{result: []domainchild.Child{{ID: "child", FamilyID: "family"}}}
		got, err := NewService(repo).ListChildren(t.Context(), actor, "family")
		if err != nil || !reflect.DeepEqual(got, repo.result) || repo.actor != actor || repo.familyID != "family" {
			t.Errorf("ListChildren = %+v, %v; repository got %+v, %q", got, err, repo.actor, repo.familyID)
		}
	}
}

func TestCreateChildRejectsInvalidInput(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input dtochild.CreateInput
	}{
		{"future birth date", dtochild.CreateInput{Name: "Rara", BirthDate: time.Now().AddDate(1, 0, 0).Format(time.DateOnly), Sex: "F"}},
		{"unknown sex", dtochild.CreateInput{Name: "Rara", BirthDate: "2024-08-01", Sex: "X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewService(&repositoryDouble{}).CreateChild(t.Context(), "member", "family", tc.input)
			if !errors.Is(err, domainchild.ErrInvalid) {
				t.Fatalf("CreateChild = %v, want ErrInvalid", err)
			}
		})
	}
}
