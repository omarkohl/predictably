package domain_test

import (
	"fmt"
	"math/big"
	"slices"
	"testing"
	"time"

	"github.com/omarkohl/predictably/internal/domain"
)

var (
	yesNo     = domain.Question{ID: 1, Title: "Yes or no?", Options: []domain.Option{{ID: 11}, {ID: 12}}}
	threeWays = domain.Question{ID: 2, Title: "Which one?", Options: []domain.Option{{ID: 21}, {ID: 22}, {ID: 23}}}
	scoringT0 = time.Date(2026, 11, 28, 20, 0, 0, 0, time.UTC)
)

func rat(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("bad rational %q", s)
	}
	return r
}

func TestBrierIsTheSquaredDistanceOverAllOptionsWithUnsetOptionsSharingTheRest(t *testing.T) {
	for _, tc := range []struct {
		name     string
		question domain.Question
		answer   int64
		values   map[int64]string
		want     string
	}{
		{"certain and right", yesNo, 11, map[int64]string{11: "100"}, "0"},
		{"certain and wrong", yesNo, 11, map[int64]string{11: "0"}, "2"},
		{"missing counts as uniform, 2 options", yesNo, 12, nil, "1/2"},
		{"missing counts as uniform, 3 options", threeWays, 22, nil, "2/3"},
		{"the unset option takes the rest", yesNo, 11, map[int64]string{11: "70"}, "0.18"},
		{"unset options share the rest evenly", threeWays, 22, map[int64]string{21: "50"}, "0.875"},
		{"decimals stay exact", threeWays, 22, map[int64]string{21: "33.3", 22: "33.3", 23: "33.4"}, "0.667334"},
		{"tiny decimals stay exact", yesNo, 11, map[int64]string{11: "99.999999", 12: "0.000001"}, "0.0000000000000002"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := domain.Brier(tc.question, tc.answer, tc.values)

			if want := rat(t, tc.want); got.Cmp(want) != 0 {
				t.Errorf("Brier = %s, want %s", got.FloatString(20), want.FloatString(20))
			}
		})
	}
}

type standings []domain.Standing

func (s standings) String() string {
	out := ""
	for _, st := range s {
		out += fmt.Sprintf("%d:#%d=%s ", st.PersonID, st.Rank, st.Score.RatString())
	}
	return out
}

func equalStandings(t *testing.T, got []domain.Standing, want []string) bool {
	t.Helper()
	rows := make([]string, len(got))
	for i, st := range got {
		rows[i] = fmt.Sprintf("%d:#%d=%s", st.PersonID, st.Rank, st.Score.RatString())
	}
	return slices.Equal(rows, want)
}

func person(id int64, answer int64, answeredAt time.Time) domain.Person {
	p := domain.Person{ID: id, Name: fmt.Sprint(id), Answers: map[int64]int64{}, AnswersLockedAt: answeredAt}
	if !answeredAt.IsZero() {
		p.Answers[yesNo.ID] = answer
	}
	return p
}

// about sets the chance that target answered option 11 ("yes").
func about(target int64, p string) map[domain.PredictionKey]string {
	return map[domain.PredictionKey]string{{Target: target, Question: yesNo.ID, Option: 11}: p}
}

func merged(parts ...map[domain.PredictionKey]string) map[domain.PredictionKey]string {
	out := map[domain.PredictionKey]string{}
	for _, p := range parts {
		for k, v := range p {
			out[k] = v
		}
	}
	return out
}

func TestScoreRanksPredictorsByTheirMeanBrierScore(t *testing.T) {
	const ana, ben, cem, dan, eve = 1, 2, 3, 4, 5
	s := domain.Session{State: domain.StateRevealed, Questions: []domain.Question{yesNo}, Persons: []domain.Person{
		person(ana, 11, scoringT0), person(ben, 12, scoringT0), person(cem, 11, scoringT0),
		person(dan, 0, time.Time{}), person(eve, 12, scoringT0),
	}}
	locked := scoringT0.Add(time.Minute)
	half := merged(about(ana, "50"), about(cem, "50"), about(eve, "50"))
	all := map[int64]domain.Predictions{
		// Dan never answered, so the value about him does not count; Eve is missing.
		ana: {Values: merged(about(ben, "0"), about(cem, "100"), about(dan, "100")), LockedAt: locked},
		ben: {Values: half, LockedAt: locked},
		cem: {Values: about(ana, "100")},
		eve: {Values: merged(about(ana, "50"), about(ben, "50"), about(cem, "50")), LockedAt: locked},
	}

	got := domain.Score(s, all)

	if want := []string{"1:#1=1/6", "2:#2=1/2", "5:#2=1/2"}; !equalStandings(t, got.Ranking, want) {
		t.Errorf("ranking = %v, want %v (Cem never locked: unranked)", standings(got.Ranking), want)
	}
	if want := []string{"2:#1=1/4", "3:#2=1/3", "1:#3=1/2", "5:#3=1/2"}; !equalStandings(t, got.Predictability, want) {
		t.Errorf("predictability = %v, want %v (only scored predictors count, Dan is no target)",
			standings(got.Predictability), want)
	}
	if got.Reference.Cmp(big.NewRat(1, 2)) != 0 {
		t.Errorf("reference = %s, want 1/2", got.Reference.RatString())
	}
	if n := len(got.Calls); n != 9 {
		t.Errorf("calls = %d, want 9 (3 scored predictors × 3 targets)", n)
	}
	if want := []int64{cem, dan}; !slices.Equal(got.Unranked, want) {
		t.Errorf("unranked = %v, want %v", got.Unranked, want)
	}
}

func TestScoreCountsTargetsWhoAnsweredAfterTheLockButNotThoseAddedAfterIt(t *testing.T) {
	const ana, ben, cem = 1, 2, 3
	locked := scoringT0.Add(time.Minute)
	late := person(cem, 11, locked.Add(time.Minute))
	late.AddedAt = locked.Add(time.Second)
	s := domain.Session{State: domain.StateRevealed, Questions: []domain.Question{yesNo}, Persons: []domain.Person{
		person(ana, 11, scoringT0), person(ben, 11, locked.Add(time.Minute)), late,
	}}
	all := map[int64]domain.Predictions{
		ana: {Values: merged(about(ben, "100"), about(cem, "100")), LockedAt: locked},
	}

	got := domain.Score(s, all)

	if want := []string{"1:#1=1/4"}; !equalStandings(t, got.Ranking, want) {
		t.Errorf("ranking = %v, want %v (Ben counts, the draft about Cem is uniform)", standings(got.Ranking), want)
	}
}

func TestScoreLeavesAPredictorWithoutTargetsUnranked(t *testing.T) {
	s := domain.Session{State: domain.StateRevealed, Questions: []domain.Question{yesNo}, Persons: []domain.Person{
		person(1, 11, scoringT0), person(2, 0, time.Time{}),
	}}

	got := domain.Score(s, map[int64]domain.Predictions{1: {LockedAt: scoringT0.Add(time.Minute)}})

	if len(got.Ranking) != 0 || len(got.Predictability) != 0 {
		t.Errorf("ranking %v, predictability %v, want both empty", standings(got.Ranking), standings(got.Predictability))
	}
	if want := []int64{1, 2}; !slices.Equal(got.Unranked, want) {
		t.Errorf("unranked = %v, want %v (locked, but nobody to predict)", got.Unranked, want)
	}
}

func TestTheReferenceIsTheMeanScoreOfAUniformGuessOverTheQuestions(t *testing.T) {
	s := domain.Session{Questions: []domain.Question{yesNo, threeWays}}

	if got := domain.Score(s, nil).Reference; got.Cmp(big.NewRat(7, 12)) != 0 {
		t.Errorf("reference = %s, want 7/12 (mean of 1/2 and 2/3)", got.RatString())
	}
}

func TestExtremeCallsSplitTheWorstAndBestPredictionsWithoutOverlap(t *testing.T) {
	calls := func(briers ...int64) []domain.Call {
		out := make([]domain.Call, len(briers))
		for i, b := range briers {
			out[i] = domain.Call{Target: int64(i + 1), Brier: big.NewRat(b, 10)}
		}
		return out
	}
	targets := func(cs []domain.Call) []int64 {
		out := []int64{}
		for _, c := range cs {
			out = append(out, c.Target)
		}
		return out
	}
	for _, tc := range []struct {
		name         string
		briers       []int64
		misses, best []int64
	}{
		{"three of each", []int64{0, 5, 20, 10, 2, 3, 15}, []int64{3, 7, 4}, []int64{1, 5, 6}},
		{"ties keep the order", []int64{5, 5, 5, 5, 5, 5, 5}, []int64{4, 5, 6}, []int64{1, 2, 3}},
		{"few calls are split", []int64{1, 9, 4, 6}, []int64{2, 4}, []int64{1, 3}},
		{"one call is a best call", []int64{7}, []int64{}, []int64{1}},
		{"none", nil, []int64{}, []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			misses, best := domain.ExtremeCalls(calls(tc.briers...), 3)

			if !slices.Equal(targets(misses), tc.misses) || !slices.Equal(targets(best), tc.best) {
				t.Errorf("misses %v, best %v; want %v, %v", targets(misses), targets(best), tc.misses, tc.best)
			}
		})
	}
}

func TestTheGroupMeanOnAnAnswerAveragesWhatTheScoredPredictorsGaveIt(t *testing.T) {
	const ana, ben, cem = 1, 2, 3
	locked := scoringT0.Add(time.Minute)
	s := domain.Session{State: domain.StateRevealed, Questions: []domain.Question{yesNo, threeWays}, Persons: []domain.Person{
		person(ana, 11, scoringT0), person(ben, 11, scoringT0), person(cem, 11, scoringT0),
	}}
	all := map[int64]domain.Predictions{
		ben: {Values: about(ana, "90"), LockedAt: locked},
		cem: {Values: about(ana, "40"), LockedAt: locked},
	}

	got := domain.MeanOnAnswers(domain.Score(s, all).Calls, ana)

	if len(got) != 1 || got[yesNo.ID].Cmp(big.NewRat(65, 100)) != 0 {
		t.Errorf("mean on Ana's answers = %v, want 13/20 on the yes-no question only (Ana did not answer the other)", got)
	}
	if got := domain.MeanOnAnswers(domain.Score(s, all).Calls, ben); got[yesNo.ID].Cmp(big.NewRat(1, 2)) != 0 {
		t.Errorf("mean on Ben's answer = %v, want 1/2 (uniform from Cem, Ana never locked)", got)
	}
}

func TestEveryScoredCallHasTheFullDistributionAndMarksTheStoredOptions(t *testing.T) {
	const ana, ben, cem = 1, 2, 3
	s := domain.Session{State: domain.StateEnded, Questions: []domain.Question{yesNo}, Persons: []domain.Person{
		person(ana, 11, scoringT0), person(ben, 12, scoringT0), person(cem, 11, scoringT0),
	}}
	all := map[int64]domain.Predictions{ana: {Values: about(ben, "70"), LockedAt: scoringT0.Add(time.Minute)}}

	calls := domain.Score(s, all).Calls

	got := make([]string, len(calls))
	for i, c := range calls {
		got[i] = fmt.Sprintf("%d→%d %s/%s %v", c.Predictor, c.Target,
			c.Probabilities[0].RatString(), c.Probabilities[1].RatString(), c.Set)
	}
	want := []string{"1→2 7/10/3/10 [true false]", "1→3 1/2/1/2 [false false]"}
	if !slices.Equal(got, want) {
		t.Errorf("calls = %q, want %q (the unset option takes the rest, nothing stored is uniform)", got, want)
	}
}
