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

func (h *Handler) learningRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/learning-log", Summary: "The learning log's rows still waiting", Response: LearningLog{}, Errors: []int{403, 500}}), h.auth(h.learningLog))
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
