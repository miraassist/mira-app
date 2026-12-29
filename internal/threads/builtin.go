package threads

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/oklog/ulid/v2"

	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/store"
)

// MemorySave is the building block "memory.save": the field "fact" goes
// to the memory of whoever started the thread (the house when unknown), at
// once; with third-party text in the thread only after a yes
// (docs/spec/third-party-mark.md, decision 9).
func MemorySave(st *store.Store, lang i18n.Lang) Finisher { return memorySave{st, lang} }

type memorySave struct {
	st   *store.Store
	lang i18n.Lang
}

func (memorySave) Async() bool { return false }

func (f memorySave) Work(ctx context.Context, th store.Thread) (Result, error) {
	fact := strings.TrimSpace(th.Fields["fact"])
	if fact == "" {
		return Result{}, errors.New("the field fact is missing")
	}
	if th.ThirdParty() {
		return Result{Proposal: fmt.Sprintf(i18n.Pick(catalog, i18n.In(ctx, f.lang)).memoryProposal, strings.TrimRight(fact, "."))}, nil
	}
	done, err := f.save(ctx, th, fact)
	if err != nil {
		return Result{}, err
	}
	return Result{Done: done}, nil
}

func (f memorySave) save(ctx context.Context, th store.Thread, fact string) (string, error) {
	owner, author := store.OwnerHouse, th.Person
	if th.Person != "" {
		owner = th.Person
	} else if strings.HasPrefix(th.Place, "area:") {
		author = th.Place
	}
	if _, err := f.st.SaveFact(ctx, store.Fact{ID: ulid.Make().String(), Text: fact, Owner: owner, Author: author,
		Source: "thread:" + th.ID}); err != nil {
		return "", err
	}
	return fmt.Sprintf(i18n.Pick(catalog, f.lang).memorySaved, fact), nil
}

func (f memorySave) Commit(ctx context.Context, th store.Thread) (string, error) {
	return f.save(ctx, th, strings.TrimSpace(th.Fields["fact"]))
}

// MessageSend is the building block "message.send": the field "message" is
// said to the thread's owner as it is, as the thread's message (or in the
// turn that still waits for it), without a yes. A remote agent's overview
// reaches its owner this way (docs/spec/remote-agents.md, decision 53).
func MessageSend() Finisher { return messageSend{} }

type messageSend struct{}

func (messageSend) Async() bool { return false }

func (messageSend) Work(_ context.Context, th store.Thread) (Result, error) {
	text := strings.TrimSpace(th.Fields["message"])
	if text == "" {
		return Result{}, errors.New("the field message is missing")
	}
	if notNeeded(text) {
		// "- …" leaves the field out on purpose: there is nothing to say.
		return Result{}, fmt.Errorf("the field message was left out: %q", text)
	}
	return Result{Done: text}, nil
}

func (messageSend) Commit(context.Context, store.Thread) (string, error) {
	return "", errors.New("message.send needs no yes")
}
