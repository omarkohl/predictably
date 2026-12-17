package domain

import (
	"crypto/subtle"
	"encoding/binary"
	"errors"
	"fmt"
)

var (
	ErrNotOpen       = errors.New("the session is not open")
	ErrNameTaken     = errors.New("this name was already chosen on another device")
	ErrAlreadyJoined = errors.New("this device already chose another name in this session")
	ErrUnknownPerson = errors.New("person not found")
	ErrCodeNeeded    = errors.New("this name was already chosen: enter its code to continue on this phone")
	ErrWrongCode     = errors.New("this code is wrong")
)

func PersonalCode(random [8]byte) string {
	return fmt.Sprintf("%04d", binary.LittleEndian.Uint64(random[:])%10000)
}

// Claimed includes a name that left its phone: it still needs its code.
func (p Person) Claimed() bool {
	return p.Device != "" || p.Code != ""
}

func (s Session) PersonOf(device string) (Person, bool) {
	if device == "" {
		return Person{}, false
	}
	for _, p := range s.Persons {
		if p.Device == device {
			return p, true
		}
	}
	return Person{}, false
}

// Claim gives a free name to the device with newCode. A name with a code moves
// to the device that knows it, so a participant can change phones.
func Claim(s Session, personID int64, device, code, newCode string) (Session, error) {
	if s.State != StateOpen {
		return Session{}, ErrNotOpen
	}
	i, err := personIndex(s, personID)
	if err != nil {
		return Session{}, err
	}
	if own, ok := s.PersonOf(device); ok {
		if own.ID == personID {
			return s, nil
		}
		return Session{}, ErrAlreadyJoined
	}
	switch p := s.Persons[i]; {
	case p.Code != "" && code == "":
		return Session{}, ErrCodeNeeded
	case p.Code != "" && subtle.ConstantTimeCompare([]byte(p.Code), []byte(code)) != 1:
		return Session{}, ErrWrongCode
	case p.Code != "":
		return withPerson(s, i, func(p *Person) { p.Device = device }), nil
	case p.Device != "":
		return Session{}, ErrNameTaken
	}
	return withPerson(s, i, func(p *Person) { p.Device, p.Code = device, newCode }), nil
}

// GiveCode covers names chosen before codes existed.
func GiveCode(s Session, device, code string) Session {
	for i, p := range s.Persons {
		if p.Device == device && device != "" && p.Code == "" {
			return withPerson(s, i, func(p *Person) { p.Code = code })
		}
	}
	return s
}

func Release(s Session, personID int64) (Session, error) {
	i, err := personIndex(s, personID)
	if err != nil {
		return Session{}, err
	}
	return withPerson(s, i, func(p *Person) { p.Device, p.Code = "", "" }), nil
}

// Leave keeps the code, so the participant can come back on any phone.
func Leave(s Session, device string) (Session, error) {
	if s.State != StateOpen {
		return Session{}, ErrNotOpen
	}
	me, ok := s.PersonOf(device)
	if !ok {
		return Session{}, ErrNotJoined
	}
	i, err := personIndex(s, me.ID)
	if err != nil {
		return Session{}, err
	}
	return withPerson(s, i, func(p *Person) { p.Device = "" }), nil
}

func personIndex(s Session, personID int64) (int, error) {
	for i, p := range s.Persons {
		if p.ID == personID {
			return i, nil
		}
	}
	return 0, ErrUnknownPerson
}

func withPerson(s Session, i int, change func(*Person)) Session {
	persons := make([]Person, len(s.Persons))
	copy(persons, s.Persons)
	change(&persons[i])
	s.Persons = persons
	return s
}
