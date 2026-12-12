// Package users keeps Home Assistant's users and whether each is an admin,
// for the signed calls of the integration (docs/spec/permissions.md,
// decisions 8 and 13): read at the start and again on Home Assistant's
// user_added, user_updated and user_removed (seen on the test HA, compat
// check HC-12), and once more for a user it does not list.
package users

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
)

// HA is what the users need of Home Assistant's websocket.
type HA interface {
	Call(ctx context.Context, command map[string]any) (json.RawMessage, error)
	Subscribe(ctx context.Context, eventType string, handler haws.EventHandler) (func(), error)
}

// events are the user changes Home Assistant reports.
var events = []string{"user_added", "user_updated", "user_removed"}

// adminGroup is Home Assistant's admin group (auth/const.py).
const adminGroup = "system-admin"

// Users are Home Assistant's users by id: admin or not.
type Users struct {
	ha  HA
	log *slog.Logger

	mu     sync.RWMutex
	admins map[string]bool

	changed chan struct{}
	// loaded is told after each read of the list (a test waits on it); nil
	// for none.
	loaded func()
}

// New are the users of ha; Start reads them.
func New(ha HA, log *slog.Logger) *Users {
	if log == nil {
		log = slog.Default()
	}
	return &Users{ha: ha, log: log, admins: map[string]bool{}, changed: make(chan struct{}, 1)}
}

// Start subscribes to the users' changes and reads them, then again on
// each change, until ctx ends; it does not wait for the first read. A failed read leaves the list as it was, with a
// log line; the next change or an unknown user reads again.
func (u *Users) Start(ctx context.Context) error {
	var stops []func()
	for _, ev := range events {
		stop, err := u.ha.Subscribe(ctx, ev, func(haws.Event) {
			// The read loop only passes the change on (never blocks).
			select {
			case u.changed <- struct{}{}:
			default:
			}
		})
		if err != nil {
			for _, s := range stops {
				s()
			}
			return fmt.Errorf("subscribe to %s: %w", ev, err)
		}
		stops = append(stops, stop)
	}
	go func() {
		defer func() {
			for _, s := range stops {
				s()
			}
		}()
		// The first read runs here, not in Start: the service's start does
		// not wait for Home Assistant.
		if err := u.load(ctx); err != nil {
			u.log.Warn("Home Assistant's users could not be read; a signed call for a user reads them again",
				"error", err)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-u.changed:
				if err := u.load(ctx); err != nil {
					u.log.Warn("Home Assistant's users could not be read again after a change; the list stays as it was",
						"error", err)
				}
			}
		}
	}()
	return nil
}

// Reload asks for the list to be read again, without waiting: on a
// connection to Home Assistant (it may have changed while it was down).
func (u *Users) Reload() {
	select {
	case u.changed <- struct{}{}:
	default:
	}
}

// Admin is whether the user is an admin; known false for a user Home
// Assistant does not list, also after reading its users again.
func (u *Users) Admin(ctx context.Context, id string) (admin, known bool) {
	if admin, known = u.lookup(id); known {
		return admin, true
	}
	if err := u.load(ctx); err != nil {
		u.log.Warn("Home Assistant's users could not be read for an unknown user", "user", id, "error", err)
		return false, false
	}
	return u.lookup(id)
}

func (u *Users) lookup(id string) (bool, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	admin, ok := u.admins[id]
	return admin, ok
}

// load reads config/auth/list: an admin is the owner, or active and in the
// group system-admin, as Home Assistant counts one (User.is_admin).
func (u *Users) load(ctx context.Context) error {
	raw, err := u.ha.Call(ctx, map[string]any{"type": "config/auth/list"})
	if err != nil {
		return fmt.Errorf("config/auth/list: %w", err)
	}
	var list []struct {
		ID       string   `json:"id"`
		IsOwner  bool     `json:"is_owner"`
		IsActive bool     `json:"is_active"`
		GroupIDs []string `json:"group_ids"`
	}
	if err := json.Unmarshal(raw, &list); err != nil {
		return fmt.Errorf("config/auth/list does not read: %w (%.200s)", err, raw)
	}
	admins := make(map[string]bool, len(list))
	for _, x := range list {
		if x.ID == "" {
			u.log.Warn("a user of config/auth/list without an id is left out", "entry", fmt.Sprintf("%+v", x))
			continue
		}
		admins[x.ID] = x.IsOwner || (x.IsActive && slices.Contains(x.GroupIDs, adminGroup))
	}
	u.mu.Lock()
	u.admins = admins
	u.mu.Unlock()
	if u.loaded != nil {
		u.loaded()
	}
	return nil
}
