package main

import "testing"

// The scheduler's lines at the end of a job, as internal/skills writes them.
func TestJobEndReadsTheSchedulersLine(t *testing.T) {
	for _, tc := range []struct {
		line           string
		ended, message bool
		err            bool
	}{
		{`time=x level=INFO msg="scheduled task done" component=skills skill=essensplan message=true`, true, true, false},
		{`time=x level=INFO msg="scheduled task done" component=skills skill=essensplan message=false`, true, false, false},
		{`time=x level=ERROR msg="scheduled task failed" component=skills skill=essensplan error="model: 503"`, true, false, true},
		{`time=x level=INFO msg="scheduled task done" component=skills skill=warnungen message=true`, false, false, false},
		{`time=x level=INFO msg="scheduled" component=skills job=essensplan/vorabend next="2026-12-02 18:00"`, false, false, false},
	} {
		ended, message, err := jobEnd(tc.line, "essensplan")
		if ended != tc.ended || message != tc.message || (err != nil) != tc.err {
			t.Errorf("%s: ended %v, message %v, err %v", tc.line, ended, message, err)
		}
	}
}
