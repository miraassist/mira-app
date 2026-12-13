package ui

import (
	"context"
	"errors"
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/companions"
)

// Companions are the companion services registered with Mira (docs/spec/companions.md).
type Companions interface {
	List(ctx context.Context) ([]companions.Companion, error)
	PassPage(w http.ResponseWriter, r *http.Request)
	PassData(w http.ResponseWriter, r *http.Request)
	// Requests, Allow and Decline are the pairing requests (decisions 50 to 54).
	Requests() []companions.OpenRequest
	Allow(ctx context.Context, id, by string) error
	Decline(ctx context.Context, id, by string) error
}

// RequestList is the answer of GET /v1/ui/companions/requests.
type RequestList struct {
	Requests []companions.OpenRequest `json:"requests"`
}

// CompanionList is the answer of GET /v1/ui/companions.
type CompanionList struct {
	Companions []companions.Companion `json:"companions"`
}

// companionRoutes are a companion's tab and the passing on (decisions 7, 8).
func (h *Handler) companionRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/companions", Right: api.PageView, Summary: "The companion services registered (their tabs)",
		Response: CompanionList{}, Errors: []int{403, 500}}), h.auth(h.companions))
	// Pairing requests, answered by an admin (docs/spec/companions.md, decisions 53, 54).
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/companions/requests", Right: api.AccessManage, Summary: "The open pairing requests of companion services",
		Response: RequestList{}, Errors: []int{403}}), h.auth(h.pairingRequests))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/companions/requests/{id}/allow", Right: api.AccessManage,
		Summary: "Allow a pairing request: Mira makes the companion's token and hands it over", Response: Deleted{},
		Errors: []int{403, 404, 409, 500, 502}}), h.auth(h.pairingAnswer(true)))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/companions/requests/{id}/decline", Right: api.AccessManage,
		Summary: "Decline a pairing request", Response: Deleted{}, Errors: []int{403, 404, 409}}), h.auth(h.pairingAnswer(false)))
	// A companion's page files: no token, like the page's own (decision 7).
	h.mux.Hidden("GET /ui/companion/{name}/{path...}", "a companion's page files, passed on (docs/spec/companions.md)",
		http.HandlerFunc(h.companionPage))
	for _, m := range []string{"GET", "PUT", "POST", "DELETE"} {
		h.mux.Handle(pageRoute(api.Route{Method: m, Path: "/v1/ui/companion/{name}/{path...}", Right: api.AccessManage,
			Summary:     "A companion's data, passed on to it for admins (docs/spec/companions.md)",
			Description: "The body and the answer are the companion's own.", Errors: []int{403, 404, 502}}),
			h.auth(h.companionData))
	}
}

func (h *Handler) companions(w http.ResponseWriter, r *http.Request) {
	if h.opts.Companions == nil {
		writeJSON(w, http.StatusOK, CompanionList{Companions: []companions.Companion{}})
		return
	}
	list, err := h.opts.Companions.List(r.Context())
	if err != nil {
		h.log.Error("could not read the companions for the page", "error", err)
		writeError(w, http.StatusInternalServerError, "the companions could not be read")
		return
	}
	writeJSON(w, http.StatusOK, CompanionList{Companions: list})
}

func (h *Handler) companionPage(w http.ResponseWriter, r *http.Request) {
	if h.opts.Companions == nil {
		http.NotFound(w, r)
		return
	}
	h.opts.Companions.PassPage(w, r)
}

func (h *Handler) companionData(w http.ResponseWriter, r *http.Request) {
	if h.opts.Companions == nil {
		writeError(w, http.StatusNotFound, "no companion "+r.PathValue("name"))
		return
	}
	h.opts.Companions.PassData(w, r)
}

func (h *Handler) pairingRequests(w http.ResponseWriter, _ *http.Request) {
	list := []companions.OpenRequest{}
	if h.opts.Companions != nil {
		list = append(list, h.opts.Companions.Requests()...)
	}
	writeJSON(w, http.StatusOK, RequestList{Requests: list})
}

// pairingAnswer allows or declines a request; the Home Assistant user who
// did it goes into the log (decision 60).
func (h *Handler) pairingAnswer(allow bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if h.opts.Companions == nil {
			writeError(w, http.StatusNotFound, "no such request")
			return
		}
		id, by := r.PathValue("id"), r.Header.Get(HeaderHAUser)
		var err error
		if allow {
			err = h.opts.Companions.Allow(r.Context(), id, by)
		} else {
			err = h.opts.Companions.Decline(r.Context(), id, by)
		}
		var handOver *companions.HandOverError
		switch {
		case err == nil:
			writeJSON(w, http.StatusOK, Deleted{Deleted: true})
		case errors.Is(err, companions.ErrNoRequest):
			writeError(w, http.StatusNotFound, "no such request")
		case errors.Is(err, companions.ErrBusy):
			writeError(w, http.StatusConflict, "the request is being answered")
		case errors.As(err, &handOver):
			// Logged where it happened, with the companion's address.
			writeError(w, http.StatusBadGateway, handOver.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
	}
}
