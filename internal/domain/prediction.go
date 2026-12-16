package domain

import (
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"maps"
	"math/big"
	"regexp"
	"slices"
	"time"
)

var (
	ErrAnswersNotLocked  = errors.New("lock your answers before you predict")
	ErrPredictionsLocked = errors.New("your predictions are locked and can no longer change")
)

var errTotalNot100 = InvalidError{message: "Every person's probabilities must add up to 100% before you lock."}

type PredictionKey struct {
	Target, Question, Option int64
}

type Predictions struct {
	Values   map[PredictionKey]string
	LockedAt time.Time
}

func (p Predictions) Locked() bool {
	return !p.LockedAt.IsZero()
}

// PredictionTargets puts the others with locked answers in the order of the
// predictor's seed; those who lock after the predictor follow in lock order.
func PredictionTargets(s Session, predictorID int64) []int64 {
	i, err := personIndex(s, predictorID)
	if err != nil || !s.Persons[i].AnswersLocked() {
		return []int64{}
	}
	me := s.Persons[i]
	var early, late []Person
	for _, p := range s.Persons {
		switch {
		case p.ID == me.ID || !p.AnswersLocked():
		case p.AnswersLockedAt.After(me.AnswersLockedAt):
			late = append(late, p)
		default:
			early = append(early, p)
		}
	}
	rank := func(p Person) uint64 {
		h := sha256.Sum256(binary.AppendVarint(slices.Clone(me.OrderSeed), p.ID))
		return binary.BigEndian.Uint64(h[:8])
	}
	slices.SortFunc(early, func(a, b Person) int { return cmp.Compare(rank(a), rank(b)) })
	slices.SortStableFunc(late, func(a, b Person) int { return a.AnswersLockedAt.Compare(b.AnswersLockedAt) })
	targets := make([]int64, 0, len(early)+len(late))
	for _, p := range slices.Concat(early, late) {
		targets = append(targets, p.ID)
	}
	return targets
}

// NewTargets answered after the predictor locked; until the session ends they
// are the only ones the predictor can still add.
func NewTargets(s Session, predictorID int64, mine Predictions) []int64 {
	if s.State != StateOpen || !mine.Locked() {
		return []int64{}
	}
	answered := map[int64]time.Time{}
	for _, p := range s.Persons {
		answered[p.ID] = p.AnswersLockedAt
	}
	return slices.DeleteFunc(PredictionTargets(s, predictorID), func(id int64) bool {
		return !answered[id].After(mine.LockedAt)
	})
}

// LockedPredictions are the values that count: drafts about persons who
// answered after the lock sit in the same store but were never locked.
func LockedPredictions(s Session, mine Predictions) map[PredictionKey]string {
	locked := map[PredictionKey]string{}
	if !mine.Locked() {
		return locked
	}
	answered := map[int64]time.Time{}
	for _, p := range s.Persons {
		answered[p.ID] = p.AnswersLockedAt
	}
	for k, v := range mine.Values {
		if at, ok := answered[k.Target]; ok && !at.After(mine.LockedAt) {
			locked[k] = v
		}
	}
	return locked
}

func NotAnswered(s Session, predictorID int64) int {
	n := 0
	for _, p := range s.Persons {
		if p.ID != predictorID && !p.AnswersLocked() {
			n++
		}
	}
	return n
}

func SavePredictionDraft(s Session, device string, mine Predictions, target, question int64, values map[int64]string) (Predictions, error) {
	me, err := predictor(s, device, mine)
	if errors.Is(err, ErrPredictionsLocked) && slices.Contains(NewTargets(s, me.ID, mine), target) {
		err = nil
	}
	if err != nil {
		return Predictions{}, err
	}
	if !slices.Contains(PredictionTargets(s, me.ID), target) {
		return Predictions{}, errUnknownTarget
	}
	if !slices.ContainsFunc(s.Questions, func(q Question) bool { return q.ID == question }) {
		return Predictions{}, errChangedElsewhere
	}
	next := maps.Clone(mine.Values)
	if next == nil {
		next = map[PredictionKey]string{}
	}
	maps.DeleteFunc(next, func(k PredictionKey, _ string) bool { return k.Target == target && k.Question == question })
	for option, p := range values {
		next[PredictionKey{Target: target, Question: question, Option: option}] = p
	}
	if err := checkPredictions(s, me, next, false); err != nil {
		return Predictions{}, err
	}
	return Predictions{Values: next, LockedAt: mine.LockedAt}, nil
}

// LockPredictions stores the confirmed values, so a late draft save cannot
// change them. The same lock again succeeds, because phones retry. Once
// locked, a new lock may only add the persons who answered since.
func LockPredictions(s Session, device string, mine Predictions, values map[PredictionKey]string, now time.Time) (Predictions, error) {
	me, err := predictor(s, device, mine)
	if errors.Is(err, ErrPredictionsLocked) {
		return addPredictions(s, me, mine, values, now)
	}
	if err != nil {
		return Predictions{}, err
	}
	if err := checkPredictions(s, me, values, true); err != nil {
		return Predictions{}, err
	}
	return Predictions{Values: maps.Clone(values), LockedAt: now}, nil
}

func addPredictions(s Session, me Person, mine Predictions, values map[PredictionKey]string, now time.Time) (Predictions, error) {
	added := NewTargets(s, me.ID, mine)
	settled := func(k PredictionKey, _ string) bool { return !slices.Contains(added, k.Target) }
	before, requested := maps.Clone(mine.Values), maps.Clone(values)
	maps.DeleteFunc(before, func(k PredictionKey, v string) bool { return !settled(k, v) })
	maps.DeleteFunc(requested, func(k PredictionKey, v string) bool { return !settled(k, v) })
	if !maps.Equal(before, requested) {
		return Predictions{}, ErrPredictionsLocked
	}
	if len(added) == 0 {
		return mine, nil
	}
	if err := checkPredictions(s, me, values, true); err != nil {
		return Predictions{}, err
	}
	return Predictions{Values: maps.Clone(values), LockedAt: now}, nil
}

func predictor(s Session, device string, mine Predictions) (Person, error) {
	if s.State != StateOpen {
		return Person{}, ErrNotOpen
	}
	me, ok := s.PersonOf(device)
	if !ok {
		return Person{}, ErrNotJoined
	}
	if !me.AnswersLocked() {
		return Person{}, ErrAnswersNotLocked
	}
	if mine.Locked() {
		return me, ErrPredictionsLocked
	}
	return me, nil
}

var decimalPercent = regexp.MustCompile(`^\d{1,3}(\.\d{1,30})?$`)

var (
	errUnknownTarget = InvalidError{message: "This person cannot be predicted. Reload the page."}
	errProbability   = InvalidError{message: "A probability must be a number from 0 to 100."}
)

func checkPredictions(s Session, me Person, values map[PredictionKey]string, complete bool) error {
	targets := map[int64]bool{}
	for _, id := range PredictionTargets(s, me.ID) {
		targets[id] = true
	}
	type pair struct{ target, question int64 }
	sums := map[pair]*big.Rat{}
	set := map[pair]int{}
	for k, v := range values {
		if !targets[k.Target] {
			return errUnknownTarget
		}
		if !s.hasOption(k.Question, k.Option) {
			return errChangedElsewhere
		}
		if !decimalPercent.MatchString(v) {
			return errProbability
		}
		p, ok := new(big.Rat).SetString(v)
		if !ok || p.Cmp(big.NewRat(100, 1)) > 0 {
			return errProbability
		}
		key := pair{k.Target, k.Question}
		if sums[key] == nil {
			sums[key] = new(big.Rat)
		}
		sums[key].Add(sums[key], p)
		set[key]++
	}
	if !complete {
		return nil
	}
	options := map[int64]int{}
	for _, q := range s.Questions {
		options[q.ID] = len(q.Options)
	}
	tolerance := big.NewRat(1, 1000)
	for key, sum := range sums {
		gap := new(big.Rat).Sub(sum, big.NewRat(100, 1))
		// Unset options take the rest, so only an overshoot breaks the total then.
		if set[key] < options[key.question] && gap.Sign() <= 0 {
			continue
		}
		if gap.Abs(gap).Cmp(tolerance) >= 0 {
			return errTotalNot100
		}
	}
	return nil
}

func PredictedTargets(s Session, predictorID int64, mine Predictions) int {
	predicted := map[int64]bool{}
	for k := range LockedPredictions(s, mine) {
		predicted[k.Target] = true
	}
	n := 0
	for _, id := range PredictionTargets(s, predictorID) {
		if predicted[id] {
			n++
		}
	}
	return n
}

// DiscardDrafts keeps only locked data: unlocked drafts are discarded when the
// session ends (requirements: Scoring), so a reopen starts without them.
func DiscardDrafts(s Session, all map[int64]Predictions) (Session, map[int64]Predictions) {
	persons := make([]Person, len(s.Persons))
	for i, p := range s.Persons {
		if !p.AnswersLocked() {
			p.Answers = map[int64]int64{}
		}
		persons[i] = p
	}
	kept := make(map[int64]Predictions, len(all))
	for id, mine := range all {
		kept[id] = Predictions{Values: LockedPredictions(s, mine), LockedAt: mine.LockedAt}
	}
	s.Persons = persons
	return s, kept
}
