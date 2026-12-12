package companions

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/excerpt"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/oklog/ulid/v2"
)

// Bounds of pairing requests (docs/spec/companions.md, decision 52) and of
// the hand-over (decision 53).
const (
	maxRequests     = 5
	requestLifetime = 15 * time.Minute
	handOverTimeout = 5 * time.Second
)

// Errors of answering a pairing request.
var (
	// ErrNoRequest: no open request of that id (answered, expired, or
	// dropped by a restart).
	ErrNoRequest = errors.New("no such pairing request")
	// ErrBusy: the request is being allowed or declined right now.
	ErrBusy = errors.New("the pairing request is being answered")
)

// PairingRequest is the body of POST /v1/companions/requests: the fields of
// a registration (decision 50).
type PairingRequest struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Token string `json:"token"`
	// PublicKey is the companion's Ed25519 key for its signed calls,
	// pinned when the owner allows the request (docs/spec/permissions.md,
	// decision 17).
	PublicKey string `json:"public_key,omitempty"`
}

// PairingCode is the answer to a pairing request: the code the companion
// shows, and when the request expires (decisions 50, 51).
type PairingCode struct {
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
}

// OpenRequest is an open pairing request as Mira's page shows it: never the
// companion's token.
type OpenRequest struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Title   string    `json:"title"`
	URL     string    `json:"url"`
	Code    string    `json:"code"`
	Expires time.Time `json:"expires"`
	// Replaces is true when a companion of that name is paired (decision 53).
	Replaces bool `json:"replaces,omitempty"`
	// Error is why the last hand-over failed; empty before one.
	Error string `json:"error,omitempty"`
}

// Paired is the body Mira sends to <url>/v1/paired (decision 53).
type Paired struct {
	Token string `json:"token"`
}

// HandOverError is a hand-over to the companion that failed; the page shows
// it on the card (decision 53).
type HandOverError struct{ Err error }

func (e *HandOverError) Error() string { return e.Err.Error() }
func (e *HandOverError) Unwrap() error { return e.Err }

type request struct {
	OpenRequest
	token     string
	publicKey string
	timer     clock.Timer
	busy      bool
}

// pairing holds the open requests, in memory only (decision 52).
type pairing struct {
	mu   sync.Mutex
	open map[string]*request
}

func (h *Handler) clock() clock.Clock { return clock.Or(h.Clock) }

func (h *Handler) registerPairing(mux *api.Mux) {
	mux.Handle(api.Route{Method: http.MethodPost, Path: "/v1/companions/requests", Tag: api.TagAccess, Open: true,
		Summary:     "A companion service asks to be paired; the owner allows it on Mira's page (docs/spec/companions.md)",
		Description: "Without a token. Mira calls the companion's /v1/ping first and keeps the request in memory for 15 minutes.",
		Request:     PairingRequest{}, Response: PairingCode{}, Status: http.StatusAccepted, Errors: []int{400, 422, 429}},
		h.request)
}

// request takes a pairing request (decision 50).
func (h *Handler) request(w http.ResponseWriter, r *http.Request) {
	var in PairingRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil {
		h.log().Warn("a pairing request that cannot be read", "error", err)
		writeJSON(w, http.StatusBadRequest, Errors{Errors: map[string]string{"body": "not a pairing request: " + err.Error()}})
		return
	}
	errs := check(in.Name, in.Title, in.URL, in.Token)
	if in.PublicKey != "" {
		if _, err := access.ParsePublicKey(in.PublicKey); err != nil {
			errs["public_key"] = err.Error()
		}
	}
	if len(errs) > 0 {
		h.log().Warn("a pairing request refused", "name", in.Name, "url", in.URL, "errors", errs)
		writeJSON(w, http.StatusBadRequest, Errors{Errors: errs})
		return
	}
	addr := strings.TrimRight(in.URL, "/")
	if err := h.ping(r.Context(), addr, in.Token); err != nil {
		h.log().Warn("companion not reached", "name", in.Name, "url", addr, "error", err)
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "Mira cannot reach " + addr + ": " + err.Error()})
		return
	}
	code, err := digits(4)
	if err != nil {
		h.log().Error("no code for a pairing request", "name", in.Name, "error", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "no code could be made"})
		return
	}
	replaces := false
	if all, err := h.Store.Companions(r.Context()); err != nil {
		// Only the card's hint is missing; the owner still sees the request.
		h.log().Warn("the companions could not be read for a pairing request; the card does not say whether it replaces one",
			"name", in.Name, "error", err)
	} else {
		for _, c := range all {
			replaces = replaces || c.Name == in.Name
		}
	}
	req := &request{OpenRequest: OpenRequest{ID: strings.ToLower(ulid.Make().String()), Name: in.Name, Title: in.Title, URL: addr, Code: code,
		Expires: h.clock().Now().Add(requestLifetime), Replaces: replaces}, token: in.Token, publicKey: in.PublicKey}

	h.pairing.mu.Lock()
	if h.pairing.open == nil {
		h.pairing.open = map[string]*request{}
	}
	var replaced *request
	for _, o := range h.pairing.open {
		if o.URL == addr && !o.busy {
			replaced = o
		}
	}
	if replaced != nil {
		replaced.timer.Stop()
		delete(h.pairing.open, replaced.ID)
	}
	if len(h.pairing.open) >= maxRequests {
		h.pairing.mu.Unlock()
		h.log().Warn("a pairing request refused: too many open", "name", in.Name, "url", addr, "open", maxRequests)
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "too many pairing requests; try again in a few minutes"})
		return
	}
	// Busy until its notification is made: an answer before it would
	// dismiss a notification that comes only afterwards (signals, not
	// timing).
	req.busy = true
	h.pairing.open[req.ID] = req
	req.timer = h.clock().AfterFunc(requestLifetime, func() { h.expire(req.ID) })
	h.pairing.mu.Unlock()

	h.log().Info("companion pairing requested", "name", in.Name, "title", in.Title, "url", addr, "replaces", replaces)
	ctx := context.WithoutCancel(r.Context())
	if replaced != nil {
		h.dismiss(ctx, replaced.ID)
	}
	h.notify(ctx, req.OpenRequest)
	if h.release(req, false, "") {
		h.dismiss(ctx, req.ID)
	}
	writeJSON(w, http.StatusAccepted, PairingCode{Code: code, Expires: req.Expires})
}

// expire drops a request whose time is up (decision 52).
func (h *Handler) expire(id string) {
	h.pairing.mu.Lock()
	req, ok := h.pairing.open[id]
	if ok && !req.busy {
		delete(h.pairing.open, id)
	}
	h.pairing.mu.Unlock()
	if !ok || req.busy {
		return
	}
	h.log().Info("companion pairing expired", "name", req.Name, "url", req.URL)
	h.dismiss(context.Background(), id)
}

// Requests are the open pairing requests for Mira's page, oldest first.
func (h *Handler) Requests() []OpenRequest {
	h.pairing.mu.Lock()
	defer h.pairing.mu.Unlock()
	out := make([]OpenRequest, 0, len(h.pairing.open))
	for _, r := range h.pairing.open {
		out = append(out, r.OpenRequest)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Expires.Before(out[j].Expires) })
	return out
}

// take marks a request as being answered, so a second click waits for none.
func (h *Handler) take(id string) (*request, error) {
	h.pairing.mu.Lock()
	defer h.pairing.mu.Unlock()
	req, ok := h.pairing.open[id]
	switch {
	case !ok:
		return nil, ErrNoRequest
	case req.busy:
		return nil, ErrBusy
	}
	req.busy = true
	return req, nil
}

// release ends answering a request: done drops it, else it stays open with
// why (empty: no error). expired is true when its time ran out meanwhile
// and it is dropped now; the caller dismisses its notification then.
func (h *Handler) release(req *request, done bool, why string) (expired bool) {
	h.pairing.mu.Lock()
	defer h.pairing.mu.Unlock()
	req.busy = false
	if done {
		req.timer.Stop()
		delete(h.pairing.open, req.ID)
		return false
	}
	req.Error = why
	if !h.clock().Now().Before(req.Expires) {
		delete(h.pairing.open, req.ID)
		h.log().Info("companion pairing expired", "name", req.Name, "url", req.URL)
		return true
	}
	return false
}

// Allow pairs the companion of a request (decision 53): its token and its
// registration are kept, then the token is handed to the companion. A
// hand-over that fails deletes both again; the request stays open with the
// error. by is the Home Assistant user who allowed it, for the log.
func (h *Handler) Allow(ctx context.Context, id, by string) error {
	req, err := h.take(id)
	if err != nil {
		return err
	}
	fail := func(why string) {
		if h.release(req, false, why) {
			h.dismiss(context.WithoutCancel(ctx), req.ID)
		}
	}
	token, row, err := access.NewCompanion(req.Name)
	if err != nil {
		fail(err.Error())
		h.log().Error("no companion token could be made; nothing kept", "name", req.Name, "error", err)
		return err
	}
	// Kept before the hand-over: the companion registers as soon as it has
	// the token, and its registration must find it (decision 55).
	kept, replaced, err := h.Store.PairCompanion(ctx, row, store.Companion{Name: req.Name, Title: req.Title,
		URL: req.URL, Token: req.token})
	if err != nil {
		fail(err.Error())
		h.log().Error("a companion's pairing could not be kept; nothing kept", "name", req.Name, "error", err)
		return err
	}
	h.Tokens.Forget(replaced...)
	h.Tokens.Remember(kept)
	// Its key, for its signed calls (decision 17); none given: it pins it
	// on its first signed call.
	if err := h.Tokens.PinCompanionKey(ctx, req.Name, req.publicKey); err != nil {
		h.log().Error("a companion's key could not be kept; it pins its key on its first signed call", "name", req.Name,
			"error", err)
	}
	if err := h.handOver(ctx, req, token); err != nil {
		// Nothing half paired: the token and the registration go again.
		if _, derr := h.Tokens.Delete(context.WithoutCancel(ctx), kept.ID); derr != nil {
			h.log().Error("a companion token whose hand-over failed could not be deleted; delete it on the page",
				"name", req.Name, "error", derr)
		}
		fail(err.Error())
		h.log().Warn("companion pairing: the companion did not take its token; nothing kept",
			"name", req.Name, "url", req.URL, "replaced", len(replaced), "error", err)
		return &HandOverError{Err: err}
	}
	h.release(req, true, "")
	h.log().Info("companion pairing allowed", "name", req.Name, "url", req.URL, "by", by, "replaced", len(replaced))
	h.dismiss(context.WithoutCancel(ctx), req.ID)
	return nil
}

// Decline drops a request; the companion is not called (decision 54).
func (h *Handler) Decline(ctx context.Context, id, by string) error {
	req, err := h.take(id)
	if err != nil {
		return err
	}
	h.release(req, true, "")
	h.log().Info("companion pairing declined", "name", req.Name, "url", req.URL, "by", by)
	h.dismiss(context.WithoutCancel(ctx), req.ID)
	return nil
}

// handOver calls POST <url>/v1/paired with the companion's own token, once
// (decision 53): the owner's next click is the retry.
func (h *Handler) handOver(ctx context.Context, req *request, token string) error {
	ctx, cancel := clock.WithTimeout(ctx, h.clock(), handOverTimeout)
	defer cancel()
	body, err := json.Marshal(Paired{Token: token})
	if err != nil {
		return err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, req.URL+"/v1/paired", bytes.NewReader(body))
	if err != nil {
		return err
	}
	hr.Header.Set("Content-Type", "application/json")
	hr.Header.Set("Authorization", "Bearer "+req.token)
	resp, err := h.client().Do(hr)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s/v1/paired answered %d: %s", req.URL, resp.StatusCode, excerpt.Bytes(answer))
	}
	return nil
}

// notify shows the request in Home Assistant (decisions 45, 58); a failure
// only leaves a log line: the card is there all the same.
func (h *Handler) notify(ctx context.Context, r OpenRequest) {
	if h.Notify == nil {
		return
	}
	title, msg := "Mira Pro möchte sich mit Mira verbinden", "%s unter %s möchte sich mit Mira verbinden. Erlaube es in Mira unter Einrichtung → Verbindungen, wenn dort der Code %s steht wie in %s. [Mira öffnen](/mira)"
	if h.Language != nil && h.Language() == "en" {
		title, msg = "Mira Pro wants to connect to Mira", "%s at %s wants to connect to Mira. Allow it in Mira under Setup → Connections when the code there is %s, as in %s. [Open Mira](/mira)"
	}
	title = strings.Replace(title, "Mira Pro", r.Title, 1)
	if err := h.Notify(ctx, notificationID(r.ID), title, fmt.Sprintf(msg, r.Title, r.URL, r.Code, r.Title)); err != nil {
		h.log().Warn("the notification of a pairing request could not be made; the card on Mira's page is there",
			"name", r.Name, "error", err)
	}
}

func (h *Handler) dismiss(ctx context.Context, id string) {
	if h.Dismiss == nil {
		return
	}
	if err := h.Dismiss(ctx, notificationID(id)); err != nil {
		h.log().Warn("the notification of a pairing request could not be dismissed", "id", notificationID(id), "error", err)
	}
}

func notificationID(id string) string { return "mira_pairing_" + id }

// digits is n random decimal digits.
func digits(n int) (string, error) {
	var b strings.Builder
	for range n {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteByte(byte('0' + d.Int64()))
	}
	return b.String(), nil
}
