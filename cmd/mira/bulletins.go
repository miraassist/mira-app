package main

import (
	"context"
	"net/url"

	"github.com/miraassist/mira-app/internal/bulletins"
	"github.com/miraassist/mira-app/internal/clock"
)

// The bulletins (docs/spec/bulletins.md): read from mira-assist.com at the
// start and once a day, in the HA app and in a build that is no release too
// (decisions 15, 16); the page shows admins those that apply.

// startBulletins starts the read; bulletins.url, set on the test stack only,
// replaces the address (decision 17). One that is no http or https address
// is named in an error, and nothing is read.
func (a *app) startBulletins(ctx context.Context) {
	addr := a.liveConfig().Bulletins.URL
	if addr != "" {
		u, err := url.Parse(addr)
		if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
			a.log.Error("bulletins.url is no http or https address; no bulletins are read", "url", addr)
			return
		}
	}
	w := bulletins.New(bulletins.Options{Version: version, URL: addr, Clock: a.clock, Log: a.log.With("component", "bulletins")})
	a.bulletins = w
	a.goRun(ctx, "bulletins", func(ctx context.Context) error {
		w.Run(ctx)
		return nil
	})
}

// house is what a bulletin is matched against now: the versions of Mira's
// parts this service knows and the model entries of mira.yaml (step 6).
func (a *app) house() bulletins.House {
	h := bulletins.House{Versions: map[string]string{"service": version}}
	if runsAsApp() {
		h.Versions["app"] = version
	}
	if v, ok := a.integrationVersion.Load().(string); ok {
		h.Versions["integration"] = v
	}
	for _, m := range a.liveConfig().Models {
		if m.Model != "" {
			h.Models = append(h.Models, bulletins.Model{ID: m.Model, Host: bulletins.HostOf(m.BaseURL)})
		}
	}
	return h
}

// bulletinBoard is the page's side of the bulletins (step 7).
type bulletinBoard struct{ a *app }

func (b bulletinBoard) applying(ctx context.Context, user string) ([]bulletins.Bulletin, error) {
	if b.a.bulletins == nil {
		return nil, nil
	}
	list, _ := b.a.bulletins.Bulletins()
	dismissed, err := b.a.store.DismissedBulletins(ctx, user)
	if err != nil {
		return nil, err
	}
	return bulletins.Applying(list, b.a.house(), clock.Or(b.a.clock).Now(), dismissed), nil
}

func (b bulletinBoard) List(ctx context.Context, user, lang string) ([]bulletins.Shown, error) {
	list, err := b.applying(ctx, user)
	if err != nil {
		return nil, err
	}
	return bulletins.Show(list, lang), nil
}

func (b bulletinBoard) Dismiss(ctx context.Context, user, id string) error {
	list, err := b.applying(ctx, user)
	if err != nil {
		return err
	}
	for _, x := range list {
		if x.ID != id {
			continue
		}
		if x.Kind == "security" {
			return bulletins.ErrSecurity
		}
		return b.a.store.DismissBulletin(ctx, user, id)
	}
	return bulletins.ErrUnknown
}
