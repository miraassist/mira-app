package diag

import "time"

// ViewRows is how many rows each part of the tab "Diagnose" shows
// (docs/spec/diagnostics.md, decision 7).
const ViewRows = 100

// View is what the tab "Diagnose" shows: the household's own data as it is,
// for its admin (decision 8). A part that cannot be read is named in Errors
// (decision 9); More counts the rows of a part beyond ViewRows.
type View struct {
	Mira        Mira              `json:"mira"`
	Problems    []Problem         `json:"problems"`
	Log         []Line            `json:"log"`
	LogDropped  int               `json:"log_dropped"`
	Threads     []ViewThread      `json:"threads"`
	Messages    []ViewMessage     `json:"messages"`
	Assessments []ViewAssessment  `json:"assessments"`
	More        map[string]int    `json:"more,omitempty"`
	Errors      map[string]string `json:"errors,omitempty"`
}

// ViewThread is an open thread.
type ViewThread struct {
	ID      string    `json:"id"`
	Target  string    `json:"target"`
	Person  string    `json:"person"`
	Area    string    `json:"area"`
	State   string    `json:"state"`
	Filled  int       `json:"filled"`
	Fields  int       `json:"fields"`
	Updated time.Time `json:"updated"`
	Expires time.Time `json:"expires"`
}

// ViewMessage is a message that waits.
type ViewMessage struct {
	ID         string    `json:"id"`
	Kind       string    `json:"kind"`
	Importance int       `json:"importance"`
	Receiver   string    `json:"receiver"`
	Text       string    `json:"text"`
	Created    time.Time `json:"created"`
	Expires    time.Time `json:"expires"`
}

// ViewAssessment is one judgement of a task.
type ViewAssessment struct {
	Time       time.Time `json:"time"`
	Task       string    `json:"task"`
	Kind       string    `json:"kind"`
	Goal       string    `json:"goal"`
	Importance int       `json:"importance"`
	Answer     bool      `json:"answer"`
	Spoken     string    `json:"spoken"`
}

// Cut keeps the first ViewRows rows of a part and notes how many more.
func Cut[T any](v *View, part string, rows []T) []T {
	if len(rows) <= ViewRows {
		return rows
	}
	if v.More == nil {
		v.More = map[string]int{}
	}
	v.More[part] = len(rows) - ViewRows
	return rows[:ViewRows]
}
