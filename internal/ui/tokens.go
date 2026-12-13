package ui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/store"
)

// Tokens are the named access tokens beside the integration's, listed and
// deleted by admins on the page (docs/spec/access-tokens.md); the page makes
// none any more: a companion gets its token by a pairing
// (docs/spec/companions.md, decision 46). Deleting a companion token
// disconnects its companion (decision 56).
type Tokens interface {
	Make(ctx context.Context, name string, roles ...string) (string, access.Token, error)
	List(ctx context.Context) ([]access.Token, error)
	Delete(ctx context.Context, id string) (access.Token, error)
	Activity(ctx context.Context, id string, limit, offset int) ([]store.AccessCall, error)
}

// activityPage is how many calls the page shows at once.
const activityPage = 50

func (h *Handler) tokenRoutes() {
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/tokens", Right: api.AccessManage, Summary: "The access tokens (not with a partner token)", Response: TokenList{}, Errors: []int{403, 500}}), h.auth(h.listTokens))
	h.mux.Handle(pageRoute(api.Route{Method: "POST", Path: "/v1/ui/tokens", Right: api.AccessManage, Summary: "Make a token for the inbox (role inbox), shown once (docs/spec/permissions.md, decision 12)", Request: TokenRequest{}, Response: MadeToken{}, Errors: []int{400, 403, 409, 500}}), h.auth(h.makeToken))
	h.mux.Handle(pageRoute(api.Route{Method: "DELETE", Path: "/v1/ui/tokens/{id}", Right: api.AccessManage, Summary: "Delete an access token", Response: Deleted{}, Errors: []int{403, 404, 500}}), h.auth(h.deleteToken))
	h.mux.Handle(pageRoute(api.Route{Method: "GET", Path: "/v1/ui/tokens/{id}/activity", Right: api.AccessManage, Summary: "A token's partner activity, 50 at a time", Response: TokenActivity{}, Query: []api.Param{{Name: "offset", Description: "Where the page starts"}}, Errors: []int{403, 500}}), h.auth(h.tokenActivity))
}

// TokenRequest is a token the page makes: its name and its roles; the page
// makes only the inbox's (role inbox), a companion's comes by its pairing.
type TokenRequest struct {
	Name  string   `json:"name"`
	Roles []string `json:"roles"`
}

// MadeToken is a made token, shown this once.
type MadeToken struct {
	Token string       `json:"token"`
	Made  access.Token `json:"made"`
}

// pageRoles are the roles the page may give a token.
var pageRoles = []string{access.RoleInbox}

func (h *Handler) makeToken(w http.ResponseWriter, r *http.Request) {
	if h.opts.Tokens == nil {
		writeError(w, http.StatusNotFound, "no access tokens here")
		return
	}
	var in TokenRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "body must be {name, roles}: "+err.Error())
		return
	}
	if len(in.Roles) == 0 {
		in.Roles = []string{access.RoleInbox}
	}
	for _, role := range in.Roles {
		if !slices.Contains(pageRoles, role) {
			h.log.Warn("the page asked for a token with a role it may not give; refused", "role", role)
			writeError(w, http.StatusBadRequest, fmt.Sprintf("the page makes tokens with the role inbox only, not %q", role))
			return
		}
	}
	token, made, err := h.opts.Tokens.Make(r.Context(), in.Name, in.Roles...)
	switch {
	case errors.Is(err, access.ErrNameTaken):
		writeError(w, http.StatusConflict, "a token of that name exists")
		return
	case errors.Is(err, access.ErrNoName):
		writeError(w, http.StatusBadRequest, err.Error())
		return
	case err != nil:
		h.log.Error("could not make an access token", "name", in.Name, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	h.log.Info("access token made on the page", "name", made.Name, "roles", strings.Join(made.Roles, ","),
		"by", r.Header.Get(HeaderHAUser))
	writeJSON(w, http.StatusOK, MadeToken{Token: token, Made: made})
}

// TokenList are the access tokens.
type TokenList struct {
	Tokens []access.Token `json:"tokens"`
}

// TokenActivity is a page of a token's partner calls; Page, the page's
// size, only when there are tokens.
type TokenActivity struct {
	Calls []store.AccessCall `json:"calls"`
	Page  int                `json:"page,omitempty"`
}

func (h *Handler) listTokens(w http.ResponseWriter, r *http.Request) {
	if h.opts.Tokens == nil {
		writeJSON(w, http.StatusOK, TokenList{Tokens: []access.Token{}})
		return
	}
	list, err := h.opts.Tokens.List(r.Context())
	if err != nil {
		h.log.Error("could not read the access tokens for the page", "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, TokenList{Tokens: list})
}

func (h *Handler) deleteToken(w http.ResponseWriter, r *http.Request) {
	if h.opts.Tokens == nil {
		writeError(w, http.StatusNotFound, "no such token")
		return
	}
	id := r.PathValue("id")
	t, err := h.opts.Tokens.Delete(r.Context(), id)
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "no such token")
		return
	case err != nil:
		h.log.Error("could not delete an access token; it still holds", "id", id, "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if t.Companion != "" {
		// Its registration went with it (docs/spec/companions.md, decisions 56 and 60).
		h.log.Info("companion disconnected", "name", t.Name, "by", r.Header.Get(HeaderHAUser))
	} else {
		h.log.Info("access token deleted on the page", "name", t.Name, "roles", strings.Join(t.Roles, ","))
	}
	writeJSON(w, http.StatusOK, Deleted{Deleted: true})
}

func (h *Handler) tokenActivity(w http.ResponseWriter, r *http.Request) {
	if h.opts.Tokens == nil {
		writeJSON(w, http.StatusOK, TokenActivity{Calls: []store.AccessCall{}})
		return
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	calls, err := h.opts.Tokens.Activity(r.Context(), r.PathValue("id"), activityPage, offset)
	if err != nil {
		h.log.Error("could not read a token's partner activity for the page", "id", r.PathValue("id"), "error", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if calls == nil {
		calls = []store.AccessCall{}
	}
	writeJSON(w, http.StatusOK, TokenActivity{Calls: calls, Page: activityPage})
}
