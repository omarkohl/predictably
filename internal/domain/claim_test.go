package domain_test

import (
	"errors"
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
	got, err := domain.Claim(openWithPersons(), 32, "phone-1")
	if err != nil {
		t.Fatal(err)
	}

	if p, ok := got.PersonOf("phone-1"); !ok || p.ID != 32 {
		t.Errorf("PersonOf(phone-1) = %+v, %v; want Ben", p, ok)
	}
	if _, ok := got.PersonOf("phone-2"); ok {
		t.Error("another device has a name")
	}
	if _, ok := got.PersonOf(""); ok {
		t.Error("the empty device has a name")
	}
}

func TestClaimingTheOwnNameAgainChangesNothing(t *testing.T) {
	s, err := domain.Claim(openWithPersons(), 32, "phone-1")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := domain.Claim(s, 32, "phone-1"); err != nil {
		t.Errorf("got %v, want no error", err)
	}
}

func TestClaimIsRefused(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1")
	if err != nil {
		t.Fatal(err)
	}
	draft := openWithPersons()
	draft.State = domain.StateDraft
	ended := openWithPersons()
	ended.State = domain.StateEnded
	tests := []struct {
		name    string
		session domain.Session
		person  int64
		device  string
		want    error
	}{
		{"name of another device", claimed, 31, "phone-2", domain.ErrNameTaken},
		{"second name for one device", claimed, 32, "phone-1", domain.ErrAlreadyJoined},
		{"unknown person", openWithPersons(), 99, "phone-1", domain.ErrUnknownPerson},
		{"draft", draft, 31, "phone-1", domain.ErrNotOpen},
		{"ended", ended, 31, "phone-1", domain.ErrNotOpen},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := domain.Claim(tt.session, tt.person, tt.device); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestReleaseFreesTheName(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1")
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
	if _, err := domain.Claim(released, 31, "phone-2"); err != nil {
		t.Errorf("another device cannot claim the released name: %v", err)
	}
	if _, err := domain.Release(claimed, 99); !errors.Is(err, domain.ErrUnknownPerson) {
		t.Errorf("unknown person: got %v, want ErrUnknownPerson", err)
	}
}

func TestEditKeepsTheClaims(t *testing.T) {
	claimed, err := domain.Claim(openWithPersons(), 31, "phone-1")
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
