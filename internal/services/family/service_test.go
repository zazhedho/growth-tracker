package family

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	domainfamily "growth-tracker/internal/domain/family"
	dtofamily "growth-tracker/internal/dto/family"
)

type repositoryDouble struct {
	actor  domainfamily.Actor
	req    dtofamily.ListRequest
	result dtofamily.ListResult
}

func (r *repositoryDouble) ListFamilies(_ context.Context, actor domainfamily.Actor, req dtofamily.ListRequest) (dtofamily.ListResult, error) {
	r.actor, r.req = actor, req
	return r.result, nil
}

func (*repositoryDouble) CreateFamily(context.Context, string, string) (domainfamily.Family, error) {
	return domainfamily.Family{}, nil
}

func (*repositoryDouble) CreateInvitation(context.Context, string, string, string, time.Time) error {
	return nil
}

func (*repositoryDouble) AcceptInvitation(context.Context, string, string) (string, error) {
	return "", nil
}

func TestListFamiliesPassesActorAndRequest(t *testing.T) {
	for _, tc := range []struct {
		name   string
		actor  domainfamily.Actor
		req    dtofamily.ListRequest
		result dtofamily.ListResult
	}{
		{"member", domainfamily.Actor{UserID: "member"}, dtofamily.ListRequest{}, dtofamily.ListResult{
			Items: []domainfamily.Family{{ID: "own-family", Role: "member"}},
		}},
		{"all", domainfamily.Actor{UserID: "admin", CanListAny: true}, dtofamily.ListRequest{Page: 2, Limit: 4}, dtofamily.ListResult{
			Items: []domainfamily.Family{{ID: "other-family"}}, Total: 5, Limit: 4,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &repositoryDouble{result: tc.result}
			got, err := NewService(repo).ListFamilies(t.Context(), tc.actor, tc.req)
			if err != nil || !reflect.DeepEqual(got, tc.result) || repo.actor != tc.actor || repo.req != tc.req {
				t.Fatalf("ListFamilies = %+v, %v; repository got %+v, %+v", got, err, repo.actor, repo.req)
			}
		})
	}
}

func TestCreateFamilyRejectsInvalidName(t *testing.T) {
	for _, name := range []string{"  ", strings.Repeat("é", 81)} {
		_, err := NewService(&repositoryDouble{}).CreateFamily(t.Context(), "member", dtofamily.CreateInput{Name: name})
		if !errors.Is(err, domainfamily.ErrInvalid) {
			t.Fatalf("CreateFamily = %v, want ErrInvalid", err)
		}
	}
}

func TestAcceptInvitationRejectsShortToken(t *testing.T) {
	_, err := NewService(&repositoryDouble{}).AcceptInvitation(t.Context(), "member", dtofamily.InvitationInput{Token: "1234567890"})
	if !errors.Is(err, domainfamily.ErrInvitation) {
		t.Fatalf("AcceptInvitation = %v, want ErrInvitation", err)
	}
}
