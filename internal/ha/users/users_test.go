package users

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	haws "github.com/miraassist/mira-app/internal/ha/ws"
)

// fakeHA lists users and reports a change when told; reads counts the
// reads of the list.
type fakeHA struct {
	mu       sync.Mutex
	list     string
	reads    int
	handlers map[string]haws.EventHandler
}

func (f *fakeHA) Call(_ context.Context, cmd map[string]any) (json.RawMessage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reads++
	return json.RawMessage(f.list), nil
}

func (f *fakeHA) Subscribe(_ context.Context, ev string, h haws.EventHandler) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.handlers == nil {
		f.handlers = map[string]haws.EventHandler{}
	}
	f.handlers[ev] = h
	return func() {}, nil
}

func (f *fakeHA) set(list string) {
	f.mu.Lock()
	f.list = list
	f.mu.Unlock()
}

const anna = `{"id":"anna","is_owner":false,"is_active":true,"group_ids":["system-admin"]}`
const ben = `{"id":"ben","is_owner":false,"is_active":true,"group_ids":["system-users"]}`

func TestUsersAreReadAgainOnAChange(t *testing.T) {
	ha := &fakeHA{list: "[" + anna + "," + ben + "]"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	u := New(ha, nil)
	loaded := make(chan struct{}, 4)
	u.loaded = func() { loaded <- struct{}{} }
	if err := u.Start(ctx); err != nil {
		t.Fatal(err)
	}
	<-loaded
	if admin, known := u.Admin(ctx, "anna"); !admin || !known {
		t.Fatalf("anna %v %v", admin, known)
	}
	if admin, known := u.Admin(ctx, "ben"); admin || !known {
		t.Fatalf("ben %v %v", admin, known)
	}
	// ben is made admin: user_updated reads the list again.
	ha.set(`[` + anna + `,{"id":"ben","is_active":true,"group_ids":["system-admin"]}]`)
	ha.handlers["user_updated"](haws.Event{EventType: "user_updated"})
	<-loaded
	if admin, _ := u.Admin(ctx, "ben"); !admin {
		t.Fatal("ben is not admin after the change")
	}
}

func TestAnUnknownUserReadsTheListOnceMore(t *testing.T) {
	ha := &fakeHA{list: "[" + anna + "]"}
	u := New(ha, nil)
	if admin, known := u.Admin(context.Background(), "mallory"); admin || known {
		t.Fatalf("mallory %v %v", admin, known)
	}
	if ha.reads != 1 {
		t.Fatalf("reads %d", ha.reads)
	}
	// The owner is an admin whatever its groups; an inactive user in the admin group is not.
	ha.set(`[{"id":"o","is_owner":true,"is_active":true,"group_ids":[]},{"id":"x","is_active":false,"group_ids":["system-admin"]}]`)
	if admin, _ := u.Admin(context.Background(), "o"); !admin {
		t.Error("the owner is no admin")
	}
	if admin, _ := u.Admin(context.Background(), "x"); admin {
		t.Error("an inactive user is admin")
	}
}
