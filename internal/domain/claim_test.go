package domain_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

func openWithPersons() domain.Session {
	s := openSession()
	s.Persons = []domain.Person{{ID: 31, Name: "Ana"}, {ID: 32, Name: "Ben"}}
	return s
}

func TestClaimGivesTheNameToTheDevice(t *testing.T) {
	got, err := domain.Claim(openWithPersons(), 32, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}

	if p, ok := got.PersonOf("phone-1"); !ok || p.ID != 32 || p.Code != "1234" {
		t.Errorf("PersonOf(phone-1) = %+v, %v; want Ben with the new code", p, ok)
	}
	if _, ok := got.PersonOf("phone-2"); ok {
		t.Error("another device has a name")
	}
	if _, ok := got.PersonOf(""); ok {
		t.Error("the empty device has a name")
	}
}

func TestTheRightCodeMovesTheNameToTheNewDevice(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}

	got, err := domain.Claim(claimed, 31, "phone-2", "1234", "5678")
	if err != nil {
		t.Fatal(err)
	}

	if p, ok := got.PersonOf("phone-2"); !ok || p.ID != 31 || p.Code != "1234" {
		t.Errorf("PersonOf(phone-2) = %+v, %v; want Ana with her code kept", p, ok)
	}
	if _, ok := got.PersonOf("phone-1"); ok {
		t.Error("the old device still has the name")
	}
}

func TestPersonalCodeIsFourDigits(t *testing.T) {
	for _, b := range [][8]byte{{}, {0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, {9, 0, 0, 0, 0, 0, 0, 0}} {
		if got := domain.PersonalCode(b); len(got) != 4 || strings.Trim(got, "0123456789") != "" {
			t.Errorf("PersonalCode(%v) = %q, want 4 digits", b, got)
		}
	}
}

func TestClaimingTheOwnNameAgainChangesNothing(t *testing.T) {
	s, err := domain.Claim(openWithPersons(), 32, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := domain.Claim(s, 32, "phone-1", "", "1234"); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

func TestClaimIsRefused(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}
	draft := openWithPersons()
	draft.State = domain.StateDraft
	ended := openWithPersons()
	ended.State = domain.StateEnded
	noCode := openWithPersons()
	noCode.Persons[0].Device = "phone-1"
	tests := []struct {
		name    string
		session domain.Session
		person  int64
		device  string
		code    string
		want    error
	}{
		{"name with a code, none given", claimed, 31, "phone-2", "", domain.ErrCodeNeeded},
		{"name with a code, wrong one", claimed, 31, "phone-2", "1235", domain.ErrWrongCode},
		{"name taken before codes existed", noCode, 31, "phone-2", "", domain.ErrNameTaken},
		{"second name for one device", claimed, 32, "phone-1", "", domain.ErrAlreadyJoined},
		{"unknown person", openWithPersons(), 99, "phone-1", "", domain.ErrUnknownPerson},
		{"draft", draft, 31, "phone-1", "", domain.ErrNotOpen},
		{"ended", ended, 31, "phone-1", "", domain.ErrNotOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := domain.Claim(tt.session, tt.person, tt.device, tt.code, "5678"); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestReleaseFreesTheName(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}

	released, err := domain.Release(claimed, 31)
	if err != nil {
		t.Fatal(err)
	}

	if _, ok := released.PersonOf("phone-1"); ok {
		t.Error("the old device still has the name")
	}
	if released.Persons[0].Code != "" {
		t.Errorf("code after release = %q, want none", released.Persons[0].Code)
	}
	if _, err := domain.Claim(released, 31, "phone-2", "", "1234"); err != nil {
		t.Errorf("another device cannot claim the released name: %v", err)
	}
	if _, err := domain.Release(claimed, 99); !errors.Is(err, domain.ErrUnknownPerson) {
		t.Errorf("unknown person: got %v, want ErrUnknownPerson", err)
	}
}

func TestEditKeepsTheClaims(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}
	input := openWithPersons()
	input.Persons = []domain.Person{{ID: 31, Name: "Anna"}, {ID: 32, Name: "Ben"}, {Name: "Cleo"}}

	got, err := domain.Edit(claimed, input, time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	if p, ok := got.PersonOf("phone-1"); !ok || p.Name != "Anna" {
		t.Errorf("PersonOf(phone-1) = %+v, %v; want Anna", p, ok)
	}
}

func TestLeaveIsRefused(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1", "", "1234")
	if err != nil {
		t.Fatal(err)
	}
	ended := claimed
	ended.State = domain.StateEnded

	if _, err := domain.Leave(claimed, "phone-2"); !errors.Is(err, domain.ErrNotJoined) {
		t.Errorf("device without a name: got %v, want ErrNotJoined", err)
	}
	if _, err := domain.Leave(ended, "phone-1"); !errors.Is(err, domain.ErrNotOpen) {
		t.Errorf("ended: got %v, want ErrNotOpen", err)
	}
}
