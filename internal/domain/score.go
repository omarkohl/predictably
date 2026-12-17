package domain

import (
	"math/big"
	"slices"
)

type Call struct {
	Predictor, Target, Question, Answer int64
	Probability                         *big.Rat
	Brier                               *big.Rat
	// Probabilities and Set follow the order of the question's options; an
	// option the predictor did not set shares the rest with the other unset ones.
	Probabilities []*big.Rat
	Set           []bool
}

type Standing struct {
	PersonID int64
	Score    *big.Rat
	Rank     int
}

type Results struct {
	Reference      *big.Rat
	Ranking        []Standing
	Predictability []Standing
	Unranked       []int64
	Calls          []Call
}

var hundred = big.NewRat(100, 1)

// Brier takes the stored values in percent; unset options share the rest
// evenly, as the sliders show them, and no values at all is a uniform guess.
func Brier(q Question, answer int64, values map[int64]string) *big.Rat {
	probabilities, _ := distribution(q, answer, values)
	return brierOf(q, answer, probabilities)
}

func brierOf(q Question, answer int64, probabilities []*big.Rat) *big.Rat {
	score := new(big.Rat)
	for i, o := range q.Options {
		d := new(big.Rat).Set(probabilities[i])
		if o.ID == answer {
			d.Sub(d, big.NewRat(1, 1))
		}
		score.Add(score, d.Mul(d, d))
	}
	return score
}

func distribution(q Question, answer int64, values map[int64]string) ([]*big.Rat, *big.Rat) {
	probabilities := make([]*big.Rat, len(q.Options))
	rest, unset := new(big.Rat).Set(hundred), 0
	for i, o := range q.Options {
		if p, ok := new(big.Rat).SetString(values[o.ID]); ok {
			probabilities[i] = p
			rest.Sub(rest, p)
		} else {
			unset++
		}
	}
	if rest.Sign() < 0 {
		rest.SetInt64(0)
	}
	share := new(big.Rat)
	if unset > 0 {
		share.Quo(rest, big.NewRat(int64(unset), 1))
	}
	ofAnswer := new(big.Rat)
	for i, o := range q.Options {
		if probabilities[i] == nil {
			probabilities[i] = new(big.Rat).Set(share)
		}
		probabilities[i].Quo(probabilities[i], hundred)
		if o.ID == answer {
			ofAnswer = probabilities[i]
		}
	}
	return probabilities, ofAnswer
}

// Score counts locked data only. A missing prediction about a target is a
// uniform guess, so predicting nobody cannot beat the reference.
func Score(s Session, all map[int64]Predictions) Results {
	r := Results{Reference: reference(s.Questions), Ranking: []Standing{}, Predictability: []Standing{}, Unranked: []int64{}, Calls: []Call{}}
	byTarget := map[int64][]*big.Rat{}
	for _, predictor := range s.Persons {
		mine := all[predictor.ID]
		if !mine.Locked() {
			continue
		}
		locked := LockedPredictions(s, mine)
		var briers []*big.Rat
		for _, target := range s.Persons {
			if target.ID == predictor.ID || !target.AnswersLocked() {
				continue
			}
			for _, q := range s.Questions {
				answer, ok := target.Answers[q.ID]
				if !ok {
					continue
				}
				values := map[int64]string{}
				set := make([]bool, len(q.Options))
				for i, o := range q.Options {
					if v, ok := locked[PredictionKey{Target: target.ID, Question: q.ID, Option: o.ID}]; ok {
						values[o.ID], set[i] = v, true
					}
				}
				probabilities, ofAnswer := distribution(q, answer, values)
				c := Call{
					Predictor: predictor.ID, Target: target.ID, Question: q.ID, Answer: answer,
					Probability: ofAnswer, Brier: brierOf(q, answer, probabilities), Probabilities: probabilities, Set: set,
				}
				r.Calls = append(r.Calls, c)
				briers = append(briers, c.Brier)
				byTarget[target.ID] = append(byTarget[target.ID], c.Brier)
			}
		}
		if len(briers) > 0 {
			r.Ranking = append(r.Ranking, Standing{PersonID: predictor.ID, Score: mean(briers)})
		}
	}
	for _, p := range s.Persons {
		if briers := byTarget[p.ID]; len(briers) > 0 {
			r.Predictability = append(r.Predictability, Standing{PersonID: p.ID, Score: mean(briers)})
		}
	}
	ranked := map[int64]bool{}
	for _, st := range r.Ranking {
		ranked[st.PersonID] = true
	}
	for _, p := range s.Persons {
		if !ranked[p.ID] {
			r.Unranked = append(r.Unranked, p.ID)
		}
	}
	rankStandings(r.Ranking)
	rankStandings(r.Predictability)
	return r
}

// MeanOnAnswers maps question IDs to the mean probability the scored
// predictors gave the target's real answer.
func MeanOnAnswers(calls []Call, target int64) map[int64]*big.Rat {
	byQuestion := map[int64][]*big.Rat{}
	for _, c := range calls {
		if c.Target == target {
			byQuestion[c.Question] = append(byQuestion[c.Question], c.Probability)
		}
	}
	out := make(map[int64]*big.Rat, len(byQuestion))
	for q, ps := range byQuestion {
		out[q] = mean(ps)
	}
	return out
}

func reference(questions []Question) *big.Rat {
	scores := make([]*big.Rat, 0, len(questions))
	for _, q := range questions {
		k := int64(len(q.Options))
		if k > 0 {
			scores = append(scores, big.NewRat(k-1, k))
		}
	}
	return mean(scores)
}

func mean(values []*big.Rat) *big.Rat {
	sum := new(big.Rat)
	if len(values) == 0 {
		return sum
	}
	for _, v := range values {
		sum.Add(sum, v)
	}
	return sum.Quo(sum, big.NewRat(int64(len(values)), 1))
}

// Equal scores share a rank and the next rank is skipped (1, 2, 2, 4).
func rankStandings(standings []Standing) {
	slices.SortStableFunc(standings, func(a, b Standing) int { return a.Score.Cmp(b.Score) })
	for i := range standings {
		if i > 0 && standings[i].Score.Cmp(standings[i-1].Score) == 0 {
			standings[i].Rank = standings[i-1].Rank
		} else {
			standings[i].Rank = i + 1
		}
	}
}

// ExtremeCalls picks up to n best and n worst calls, never the same call
// twice: with few calls, the better half are best calls.
func ExtremeCalls(calls []Call, n int) (misses, best []Call) {
	sorted := slices.Clone(calls)
	slices.SortStableFunc(sorted, func(a, b Call) int { return a.Brier.Cmp(b.Brier) })
	nBest := min(n, len(sorted)-len(sorted)/2)
	best = slices.Clone(sorted[:nBest])
	rest := sorted[nBest:]
	slices.SortStableFunc(rest, func(a, b Call) int { return b.Brier.Cmp(a.Brier) })
	misses = slices.Clone(rest[:min(n, len(rest))])
	if best == nil {
		best = []Call{}
	}
	if misses == nil {
		misses = []Call{}
	}
	return misses, best
}
