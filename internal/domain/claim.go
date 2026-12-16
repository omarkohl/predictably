package domain

import "errors"

var (
	ErrNotOpen       = errors.New("the session is not open")
	ErrNameTaken     = errors.New("this name was already chosen on another device")
	ErrAlreadyJoined = errors.New("this device already chose another name in this session")
	ErrUnknownPerson = errors.New("person not found")
)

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

func Claim(s Session, personID int64, device string) (Session, error) {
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
	if s.Persons[i].Device != "" {
		return Session{}, ErrNameTaken
	}
	return withPerson(s, i, func(p *Person) { p.Device = device }), nil
}

func Release(s Session, personID int64) (Session, error) {
	i, err := personIndex(s, personID)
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
