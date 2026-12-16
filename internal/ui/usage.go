package ui

import (
	"encoding/json"
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/usage"
)

// The usage reports on the page (docs/spec/usage-reports.md, step 3): the
// question on the start page and the switch with what is sent, admins only.

// UsageEdit is the owner's answer.
type UsageEdit struct {
	Send bool `json:"send"`
}

func (h *Handler) usageRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/usage", Right: api.ConfigEdit, Summary: "The usage reports: the owner's answer, the last report sent and the report as it would go out now", Response: usage.View{}, Errors: []int{403, 404}}), h.auth(h.usageView))
	h.mux.Handle(pageRoute(api.Route{Method: "PUT", Path: "/v1/ui/usage", Right: api.ConfigEdit, Summary: "Agree to the usage reports or withdraw", Request: UsageEdit{}, Response: usage.View{}, Errors: []int{400, 403, 404, 422}}), h.auth(h.usageSave))
}

func (h *Handler) usageView(w http.ResponseWriter, r *http.Request) {
	if h.opts.Usage == nil {
		writeError(w, http.StatusNotFound, "usage reports are not available")
		return
	}
	writeJSON(w, http.StatusOK, h.opts.Usage.View(r.Context()))
}

func (h *Handler) usageSave(w http.ResponseWriter, r *http.Request) {
	if h.opts.Usage == nil {
		writeError(w, http.StatusNotFound, "usage reports are not available")
		return
	}
	var e UsageEdit
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&e); err != nil {
		writeError(w, http.StatusBadRequest, errBadBody.Error())
		return
	}
	if err := h.opts.Usage.Set(r.Context(), e.Send); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	h.log.Info("changed on the page", "path", r.URL.Path, "method", r.Method, "send", e.Send)
	writeJSON(w, http.StatusOK, h.opts.Usage.View(r.Context()))
}
