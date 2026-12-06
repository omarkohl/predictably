package httpapi

type HealthResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type LoginRequest struct {
	Password string `json:"password"`
}

// Dates are RFC 3339 in UTC.
type SessionSummary struct {
	Code          string `json:"code"`
	Title         string `json:"title"`
	State         string `json:"state"`
	CreatedAt     string `json:"createdAt"`
	QuestionCount int    `json:"questionCount"`
	PersonCount   int    `json:"personCount"`
}

type SessionList struct {
	Sessions []SessionSummary `json:"sessions"`
}

type Session struct {
	Code       string     `json:"code"`
	Title      string     `json:"title"`
	State      string     `json:"state"`
	CreatedAt  string     `json:"createdAt"`
	NextStates []string   `json:"nextStates"`
	Questions  []Question `json:"questions"`
	Persons    []Person   `json:"persons"`
}

type Question struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Options     []Option `json:"options"`
}

type Option struct {
	ID    int64  `json:"id"`
	Label string `json:"label"`
}

type Person struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Claimed bool   `json:"claimed"`
}

type StateChange struct {
	From  string `json:"from"`
	State string `json:"state"`
}

// An input item without an id is new; one with an id keeps its identity.
type SessionInput struct {
	Title     string          `json:"title"`
	Questions []QuestionInput `json:"questions"`
	Persons   []PersonInput   `json:"persons"`
}

type QuestionInput struct {
	ID          int64         `json:"id,omitempty"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Options     []OptionInput `json:"options"`
}

type OptionInput struct {
	ID    int64  `json:"id,omitempty"`
	Label string `json:"label"`
}

type PersonInput struct {
	ID   int64  `json:"id,omitempty"`
	Name string `json:"name"`
}

type ReleaseRequest struct {
	PersonID int64 `json:"personId"`
}

// ParticipantSession is all a participant sees; meId is 0 until this device
// has chosen a name. Answers are this device's own answers only.
type ParticipantSession struct {
	Code          string              `json:"code"`
	Title         string              `json:"title"`
	State         string              `json:"state"`
	Persons       []ParticipantPerson `json:"persons"`
	MeID          int64               `json:"meId"`
	MyCode        string              `json:"myCode"`
	Questions     []Question          `json:"questions"`
	Answers       []Answer            `json:"answers"`
	AnswersLocked bool                `json:"answersLocked"`
	// Targets are the persons to predict, in this participant's order; empty
	// until the own answers are locked.
	Targets           []int64      `json:"targets"`
	Predictions       []Prediction `json:"predictions"`
	PredictionsLocked bool         `json:"predictionsLocked"`
	NewTargets        []int64      `json:"newTargets"`
}

type ParticipantPerson struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Taken     bool   `json:"taken"`
	Answered  bool   `json:"answered"`
	Predicted bool   `json:"predicted"`
}

// Code is needed only for a name that another phone already chose.
type JoinRequest struct {
	PersonID int64  `json:"personId"`
	Code     string `json:"code,omitempty"`
}

type Answer struct {
	QuestionID int64 `json:"questionId"`
	OptionID   int64 `json:"optionId"`
}

type LockAnswersRequest struct {
	Answers []Answer `json:"answers"`
}

// Probabilities are decimal strings in percent. Only values the participant
// set are sent; the rest of each 100% is split evenly.
type Prediction struct {
	TargetID    int64  `json:"targetId"`
	QuestionID  int64  `json:"questionId"`
	OptionID    int64  `json:"optionId"`
	Probability string `json:"probability"`
}

// PredictionDraft replaces the set values for one person and question.
type PredictionDraft struct {
	TargetID   int64         `json:"targetId"`
	QuestionID int64         `json:"questionId"`
	Values     []OptionValue `json:"values"`
}

type OptionValue struct {
	OptionID    int64  `json:"optionId"`
	Probability string `json:"probability"`
}

type LockPredictionsRequest struct {
	Predictions []Prediction `json:"predictions"`
}

// AdminOverview holds no answers or predictions: the admin asks for them per
// person with PersonValues.
type AdminOverview struct {
	State   string           `json:"state"`
	Persons []PersonProgress `json:"persons"`
}

// PredictedTargets counts the persons with at least one locked value, out of
// the Targets this person can predict now.
type PersonProgress struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Claimed          bool   `json:"claimed"`
	Answered         bool   `json:"answered"`
	Predicted        bool   `json:"predicted"`
	PredictedTargets int    `json:"predictedTargets"`
	Targets          int    `json:"targets"`
	Code             string `json:"code"`
}

type PersonValues struct {
	Answers           []Answer     `json:"answers"`
	AnswersLocked     bool         `json:"answersLocked"`
	Predictions       []Prediction `json:"predictions"`
	PredictionsLocked bool         `json:"predictionsLocked"`
}

// Results exist only once the session is revealed. Scores are Brier scores
// from 0 (best) to 2; Reference is the score of a uniform guess.
type Results struct {
	Title     string           `json:"title"`
	Reference float64          `json:"reference"`
	Questions []QuestionResult `json:"questions"`
	Ranking   []RankedPerson   `json:"ranking"`
	Unranked  []NamedPerson    `json:"unranked"`
	// Predictability ranks persons by the mean score others got on them.
	Predictability []RankedPerson `json:"predictability"`
	// People lists the ranked persons by rank, then the unranked ones.
	People []PersonRow `json:"people"`
	Me     MyResults   `json:"me"`
}

// Answers holds one label per question, empty when not answered. Rank and
// Score are set only when Scored.
type PersonRow struct {
	PersonID int64    `json:"personId"`
	Name     string   `json:"name"`
	Scored   bool     `json:"scored"`
	Rank     int      `json:"rank"`
	Score    float64  `json:"score"`
	Answers  []string `json:"answers"`
}

// PersonResults holds one person's answers and the predictions they locked,
// once the session is revealed.
type PersonResults struct {
	PersonID    int64                 `json:"personId"`
	Name        string                `json:"name"`
	Answers     []PersonAnswer        `json:"answers"`
	Predictions []QuestionPredictions `json:"predictions"`
}

// GroupProbability is the mean percent the scored predictors gave the answer;
// Predicted is false when nobody was scored on it.
type PersonAnswer struct {
	QuestionID       int64   `json:"questionId"`
	QuestionTitle    string  `json:"questionTitle"`
	Answered         bool    `json:"answered"`
	Answer           string  `json:"answer"`
	Predicted        bool    `json:"predicted"`
	GroupProbability float64 `json:"groupProbability"`
}

type QuestionPredictions struct {
	QuestionID int64            `json:"questionId"`
	Title      string           `json:"title"`
	Calls      []PredictionCall `json:"calls"`
}

// Answer is the label of the target's real answer; Options follow the
// question's order.
type PredictionCall struct {
	TargetID   int64         `json:"targetId"`
	TargetName string        `json:"targetName"`
	AnswerID   int64         `json:"answerId"`
	Answer     string        `json:"answer"`
	Options    []OptionShare `json:"options"`
	Score      float64       `json:"score"`
}

// Probability is in percent.
type OptionShare struct {
	OptionID    int64   `json:"optionId"`
	Label       string  `json:"label"`
	Probability float64 `json:"probability"`
}

type QuestionResult struct {
	QuestionID int64         `json:"questionId"`
	Title      string        `json:"title"`
	Options    []OptionCount `json:"options"`
}

// Count is the number of locked answers with this option.
type OptionCount struct {
	OptionID int64  `json:"optionId"`
	Label    string `json:"label"`
	Count    int    `json:"count"`
}

type NamedPerson struct {
	PersonID int64  `json:"personId"`
	Name     string `json:"name"`
}

type RankedPerson struct {
	PersonID int64   `json:"personId"`
	Name     string  `json:"name"`
	Score    float64 `json:"score"`
	Rank     int     `json:"rank"`
}

// MyResults is empty for a phone without a name. Rank and Score are set only
// when Scored.
type MyResults struct {
	PersonID      int64        `json:"personId"`
	Name          string       `json:"name"`
	Scored        bool         `json:"scored"`
	Score         float64      `json:"score"`
	Rank          int          `json:"rank"`
	BiggestMisses []ScoredCall `json:"biggestMisses"`
	BestCalls     []ScoredCall `json:"bestCalls"`
}

// Probability is the percent given to the real answer.
type ScoredCall struct {
	TargetName    string  `json:"targetName"`
	QuestionTitle string  `json:"questionTitle"`
	Answer        string  `json:"answer"`
	Probability   float64 `json:"probability"`
	Score         float64 `json:"score"`
}

// Screen is public and shown to the whole room: no IDs, answers or values.
type Screen struct {
	Code    string         `json:"code"`
	Title   string         `json:"title"`
	State   string         `json:"state"`
	Persons []ScreenPerson `json:"persons"`
}

type ScreenPerson struct {
	Name      string `json:"name"`
	Answered  bool   `json:"answered"`
	Predicted bool   `json:"predicted"`
}
