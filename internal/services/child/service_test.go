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

const (
	memberAccount = "member"
	childName     = "Rara"
)

type repositoryDouble struct {
	actor    domainchild.Actor
	familyID string
	result   []domainchild.Child
	written  domainchild.Child
	writer   string
	err      error
}

func (r *repositoryDouble) ListChildren(_ context.Context, actor domainchild.Actor, familyID string) ([]domainchild.Child, error) {
	r.actor, r.familyID = actor, familyID
	return r.result, nil
}

func (*repositoryDouble) CreateChild(context.Context, string, domainchild.Child) (domainchild.Child, error) {
	return domainchild.Child{}, nil
}

func TestListChildrenPassesActorAndFamilyID(t *testing.T) {
	for _, actor := range []domainchild.Actor{
		{UserID: memberAccount},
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
		{"future birth date", dtochild.CreateInput{Name: childName, BirthDate: time.Now().AddDate(1, 0, 0).Format(time.DateOnly), Sex: "F"}},
		{"unknown sex", dtochild.CreateInput{Name: childName, BirthDate: "2024-08-01", Sex: "X"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewService(&repositoryDouble{}).CreateChild(t.Context(), memberAccount, "family", tc.input)
			if !errors.Is(err, domainchild.ErrInvalid) {
				t.Fatalf("CreateChild = %v, want ErrInvalid", err)
			}
		})
	}
}

func (r *repositoryDouble) CheckMembership(context.Context, string, string) error { return r.err }

func (r *repositoryDouble) UpdateChild(_ context.Context, userID string, child domainchild.Child) (domainchild.Child, error) {
	r.writer, r.written = userID, child
	return child, r.err
}

func (r *repositoryDouble) DeleteChild(_ context.Context, userID, childID string) error {
	r.writer, r.written.ID = userID, childID
	return r.err
}

func TestUpdateChildValidationAndAccess(t *testing.T) {
	const userID, childID = memberAccount, "child"
	input := dtochild.CreateInput{Name: "  Rara  ", BirthDate: "2024-08-01", Sex: "F"}
	repo := &repositoryDouble{}
	svc := NewService(repo)
	got, err := svc.UpdateChild(t.Context(), userID, childID, input)
	if err != nil || got != repo.written || got.Name != childName || got.ID != childID || repo.writer != userID {
		t.Fatalf("UpdateChild = %+v, %v; repository = %+v", got, err, repo)
	}
	repo.err = domainchild.ErrBirthDateConflict
	if _, err := svc.UpdateChild(t.Context(), userID, childID, input); !errors.Is(err, repo.err) {
		t.Fatalf("conflict returned %v", err)
	}
	repo.writer, repo.err = "", nil
	input.Sex = "X"
	if _, err := svc.UpdateChild(t.Context(), userID, childID, input); !errors.Is(err, domainchild.ErrInvalid) || repo.writer != "" {
		t.Fatalf("invalid update = %v; repository writer = %q", err, repo.writer)
	}
	repo.err = domainchild.ErrNotFound
	if _, err := svc.UpdateChild(t.Context(), userID, childID, input); !errors.Is(err, repo.err) {
		t.Fatalf("invalid update outside membership = %v", err)
	}
	if err := svc.DeleteChild(t.Context(), userID, childID); !errors.Is(err, repo.err) || repo.writer != userID || repo.written.ID != childID {
		t.Fatalf("DeleteChild = %v; repository = %+v", err, repo)
	}
}
