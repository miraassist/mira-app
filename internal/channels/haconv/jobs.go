package haconv

import (
	"errors"
	"net/http"
)

// Errors of Options.RunJob (docs/spec/run-job.md, Errors): ErrJobUnknown
// answers 404, ErrJobRunning 409; any other error is the job's issue (400).
var (
	ErrJobUnknown = errors.New("no such job")
	ErrJobRunning = errors.New("the job runs already")
)

// JobStarted is POST /v1/jobs/{skill}/{job}/run's answer.
type JobStarted struct {
	Started bool `json:"started"`
}

// runJob starts a scheduled job from Home Assistant (mira.run_job,
// docs/spec/run-job.md): it waits only for the start.
func (s *Server) runJob(w http.ResponseWriter, r *http.Request) {
	skill, job := r.PathValue("skill"), r.PathValue("job")
	err := s.opts.RunJob(skill, job)
	switch {
	case errors.Is(err, ErrJobUnknown):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrJobRunning):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		s.log.Info("job started from Home Assistant", "skill", skill, "job", job)
		writeJSON(w, http.StatusAccepted, JobStarted{Started: true})
	}
}
