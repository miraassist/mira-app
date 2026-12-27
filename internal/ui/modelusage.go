package ui

import (
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/modelusage"
)

// The model usage on the tab "Modelle" (docs/spec/model-usage.md, step 2).

func (h *Handler) modelUsageRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/model-usage", Right: api.PageView, Summary: "The tokens each model entry used today, yesterday and in the last 7 and 30 days", Response: modelusage.View{}, Errors: []int{403, 404, 500}}), h.auth(h.modelUsage))
}

func (h *Handler) modelUsage(w http.ResponseWriter, r *http.Request) {
	if h.opts.ModelUsage == nil {
		writeError(w, http.StatusNotFound, "the model usage is not available")
		return
	}
	v, err := h.opts.ModelUsage(r.Context())
	if err != nil {
		h.log.Warn("the model usage could not be read", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, v)
}
