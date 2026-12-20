package haconv

import (
	"errors"
	"net/http"

	"github.com/miraassist/mira-app/internal/question"
)

// ask is mira.ask (docs/spec/automation-question.md, Step 1): the question's
// thread and message, answered with its id at once; the answer comes later
// as the event mira_answer.
func (s *Server) ask(w http.ResponseWriter, r *http.Request) {
	var req question.Request
	if err := decode(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	asked, err := s.opts.Ask(r.Context(), req, "mira.ask")
	var bad question.BadRequest
	switch {
	case errors.As(err, &bad):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, question.ErrOff):
		writeError(w, http.StatusServiceUnavailable, err.Error())
	case err != nil:
		s.log.Error("a question could not be asked", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
	default:
		writeJSON(w, http.StatusCreated, asked)
	}
}
