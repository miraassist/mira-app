package ui

import (
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
)

// The learning log on the tab Agenten (docs/spec/getting-to-know.md,
// decision 27): not secret, not prominent; for admins.

// LearningLog is whether getting to know is on and the rows still waiting
// for a learning run.
type LearningLog struct {
	On   bool          `json:"on"`
	Rows []LearningRow `json:"rows"`
}

// LearningRow is one waiting row: whose, when, from where.
type LearningRow struct {
	Person  string `json:"person"`
	At      string `json:"at"`
	Source  string `json:"source"`
	Channel string `json:"channel,omitempty"`
}

// TalkingPoints are the open talking points by person
// (docs/spec/getting-to-know.md, decision 20).
type TalkingPoints struct {
	Persons []PersonTalkingPoints `json:"persons"`
}

// PersonTalkingPoints are one person's open talking points.
type PersonTalkingPoints struct {
	Person        string             `json:"person"`
	Name          string             `json:"name"`
	TalkingPoints []TalkingPointView `json:"talking_points"`
}

// TalkingPointView is one talking point as the page shows it.
type TalkingPointView struct {
	ID     string `json:"id"`
	Line   string `json:"line"`
	Source string `json:"source"`
	From   string `json:"from"`
	Until  string `json:"until"`
}

func (h *Handler) learningRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/learning-log", Summary: "The learning log's rows still waiting", Response: LearningLog{}, Errors: []int{403, 500}}), h.auth(h.learningLog))
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/talking-points", Summary: "The open talking points by person", Response: TalkingPoints{}, Errors: []int{403, 500}}), h.auth(h.talkingPoints))
}

func (h *Handler) talkingPoints(w http.ResponseWriter, r *http.Request) {
	list, err := h.opts.Store.TalkingPoints(r.Context(), "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	const stamp = "2006-01-02 15:04"
	out := TalkingPoints{Persons: []PersonTalkingPoints{}}
	at := map[string]int{}
	for _, tp := range list {
		i, ok := at[tp.Person]
		if !ok {
			i = len(out.Persons)
			at[tp.Person] = i
			out.Persons = append(out.Persons, PersonTalkingPoints{Person: tp.Person, Name: h.personName(tp.Person)})
		}
		out.Persons[i].TalkingPoints = append(out.Persons[i].TalkingPoints, TalkingPointView{ID: tp.ID, Line: tp.Line, Source: tp.Source,
			From: tp.From.In(h.opts.Location).Format(stamp), Until: tp.Until.In(h.opts.Location).Format(stamp)})
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) learningLog(w http.ResponseWriter, r *http.Request) {
	rows, err := h.opts.Store.LearningRows(r.Context(), "")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := LearningLog{On: h.opts.GettingToKnow, Rows: []LearningRow{}}
	for i := len(rows) - 1; i >= 0; i-- { // newest first
		row := rows[i]
		out.Rows = append(out.Rows, LearningRow{Person: h.personName(row.Person), At: row.At.In(h.opts.Location).Format("2006-01-02 15:04"),
			Source: row.Source, Channel: row.Channel})
	}
	writeJSON(w, http.StatusOK, out)
}
