package ui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/bulletins"
)

// The bulletins on the start page (docs/spec/bulletins.md, step 7): an
// admin sees those that apply and dismisses all but security bulletins.

// BulletinBoard is the service's side: user is the Home Assistant user ("" on
// the page on its own), lang the page's language.
type BulletinBoard interface {
	List(ctx context.Context, user, lang string) ([]bulletins.Shown, error)
	Dismiss(ctx context.Context, user, id string) error
	// Versions are the versions of Mira's parts the service knows, by
	// component, and whether it runs as the HA app.
	Versions() (map[string]string, bool)
}

// BulletinList is what the start page shows: the bulletins and, above
// them, the versions of Mira's parts that run here (step 8).
type BulletinList struct {
	Bulletins []bulletins.Shown `json:"bulletins"`
	Versions  map[string]string `json:"versions,omitempty"`
	RunsAsApp bool              `json:"runs_as_app,omitempty"`
}

// BulletinDismiss is the bulletin an admin dismisses.
type BulletinDismiss struct {
	ID string `json:"id"`
}

func (h *Handler) bulletinRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/bulletins", Right: api.PageView, Query: []api.Param{{Name: "lang", Description: "The page's language: each bulletin's text comes in it, else in English"}}, Summary: "The bulletins that apply to the house, for admins; empty for anyone else", Response: BulletinList{}, Errors: []int{500}}), h.authAnyone(h.bulletinList))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/bulletins/dismiss", Right: api.PageView, Summary: "Dismiss a bulletin for the calling admin; a security bulletin is refused", Request: BulletinDismiss{}, Response: BulletinList{}, Errors: []int{400, 403, 404, 500}}), h.auth(h.bulletinDismiss))
}

func (h *Handler) bulletinList(w http.ResponseWriter, r *http.Request) {
	out := BulletinList{Bulletins: []bulletins.Shown{}}
	if h.opts.Bulletins == nil || !h.viewer(r).admin {
		writeJSON(w, http.StatusOK, out)
		return
	}
	list, err := h.opts.Bulletins.List(r.Context(), r.Header.Get(HeaderHAUser), r.URL.Query().Get("lang"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list != nil {
		out.Bulletins = list
	}
	out.Versions, out.RunsAsApp = h.opts.Bulletins.Versions()
	writeJSON(w, http.StatusOK, out)
}

func (h *Handler) bulletinDismiss(w http.ResponseWriter, r *http.Request) {
	if h.opts.Bulletins == nil {
		writeError(w, http.StatusNotFound, bulletins.ErrUnknown.Error())
		return
	}
	var d BulletinDismiss
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&d); err != nil || d.ID == "" {
		writeError(w, http.StatusBadRequest, errBadBody.Error())
		return
	}
	user := r.Header.Get(HeaderHAUser)
	switch err := h.opts.Bulletins.Dismiss(r.Context(), user, d.ID); {
	case errors.Is(err, bulletins.ErrSecurity):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case errors.Is(err, bulletins.ErrUnknown):
		writeError(w, http.StatusNotFound, err.Error())
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.log.Info("bulletin dismissed on the page", "id", d.ID)
	h.bulletinList(w, r)
}
