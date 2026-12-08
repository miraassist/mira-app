package main

import (
	"context"
	"errors"

	"github.com/miraassist/mira-app/internal/removal"
	"github.com/miraassist/mira-app/internal/skillha"
)

// cleanup is POST /v1/cleanup (docs/spec/removal.md): Mira's automations,
// the switched-on skills' scripts and her blueprints leave Home Assistant
// before the integration lets go of the service.
func (a *app) cleanup(ctx context.Context) (removal.Result, error) {
	if a.ha == nil || a.removal == nil || !a.ha.Connected() {
		return removal.Result{}, errors.New("home assistant is not connected")
	}
	return a.removal.Run(ctx), nil
}

// skillScripts are the ids of the scripts the switched-on skills declare.
func (a *app) skillScripts() []string {
	var ids []string
	for _, sk := range a.skillsOn {
		for _, s := range sk.Scripts {
			ids = append(ids, skillha.AutomationID(sk.Name, s.ID))
		}
	}
	return ids
}
