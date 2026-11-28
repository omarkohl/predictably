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
	Questions     []Question          `json:"questions"`
	Answers       []Answer            `json:"answers"`
	AnswersLocked bool                `json:"answersLocked"`
}

type ParticipantPerson struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Taken bool   `json:"taken"`
}

type JoinRequest struct {
	PersonID int64 `json:"personId"`
}

type Answer struct {
	QuestionID int64 `json:"questionId"`
	OptionID   int64 `json:"optionId"`
}

type LockAnswersRequest struct {
	Answers []Answer `json:"answers"`
}
