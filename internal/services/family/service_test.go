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

const memberAccount = "member-account"

type repositoryDouble struct {
	actor     domainfamily.Actor
	req       dtofamily.ListRequest
	result    dtofamily.ListResult
	familyID  string
	members   []domainfamily.Member
	writeArgs []string
	err       error
}

func (r *repositoryDouble) ListMembers(_ context.Context, actor domainfamily.Actor, familyID string) ([]domainfamily.Member, error) {
	r.actor, r.familyID = actor, familyID
	return r.members, r.err
}

func TestListMembersPassesActorAndFamilyID(t *testing.T) {
	actor := domainfamily.Actor{UserID: "admin", CanListAny: true}
	repo := &repositoryDouble{members: []domainfamily.Member{{UserID: "owner", Role: "owner"}}}
	const familyID = "family"
	service := NewService(repo)
	got, err := service.ListMembers(t.Context(), actor, familyID)
	if err != nil || !reflect.DeepEqual(got, repo.members) || repo.actor != actor || repo.familyID != familyID {
		t.Fatalf("ListMembers = %+v, %v; repository got %+v, %q", got, err, repo.actor, repo.familyID)
	}
	repo.err = domainfamily.ErrNotFound
	if _, err := service.ListMembers(t.Context(), actor, familyID); !errors.Is(err, repo.err) {
		t.Fatalf("ListMembers error = %v, want %v", err, repo.err)
	}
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
		{"member", domainfamily.Actor{UserID: memberAccount}, dtofamily.ListRequest{}, dtofamily.ListResult{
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
		_, err := NewService(&repositoryDouble{}).CreateFamily(t.Context(), memberAccount, dtofamily.CreateInput{Name: name})
		if !errors.Is(err, domainfamily.ErrInvalid) {
			t.Fatalf("CreateFamily = %v, want ErrInvalid", err)
		}
	}
}

func TestAcceptInvitationRejectsShortToken(t *testing.T) {
	_, err := NewService(&repositoryDouble{}).AcceptInvitation(t.Context(), memberAccount, dtofamily.InvitationInput{Token: "1234567890"})
	if !errors.Is(err, domainfamily.ErrInvitation) {
		t.Fatalf("AcceptInvitation = %v, want ErrInvitation", err)
	}
}

func (r *repositoryDouble) DeleteFamily(_ context.Context, userID, familyID string) error {
	r.writeArgs = []string{"delete", userID, familyID}
	return r.err
}

func (r *repositoryDouble) RemoveMember(_ context.Context, userID, familyID, memberID string) error {
	r.writeArgs = []string{"remove", userID, familyID, memberID}
	return r.err
}

func (r *repositoryDouble) LeaveFamily(_ context.Context, userID, familyID string) error {
	r.writeArgs = []string{"leave", userID, familyID}
	return r.err
}

func TestFamilyWritesUseCallerIdentity(t *testing.T) {
	const userID, familyID, memberID = "caller", "family", "other-member"
	ctx := t.Context()
	repo := &repositoryDouble{}
	svc := NewService(repo)
	for _, tc := range []struct {
		write func() error
		args  []string
		err   error
	}{
		{func() error { return svc.DeleteFamily(ctx, userID, familyID) }, []string{"delete", userID, familyID}, domainfamily.ErrNotFound},
		{func() error { return svc.RemoveMember(ctx, userID, familyID, memberID) }, []string{"remove", userID, familyID, memberID}, domainfamily.ErrOwnerRemoval},
		{func() error { return svc.LeaveFamily(ctx, userID, familyID) }, []string{"leave", userID, familyID}, domainfamily.ErrOwnerLeave},
	} {
		repo.err = tc.err
		if err := tc.write(); !errors.Is(err, tc.err) || !reflect.DeepEqual(repo.writeArgs, tc.args) {
			t.Fatalf("write = %v; repository got %v", err, repo.writeArgs)
		}
	}
}
