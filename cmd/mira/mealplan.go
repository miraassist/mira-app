package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/mealplan"
)

// readRecipe is the skill essensplan's agent essensplan.zutaten
// (docs/spec/meal-plan.md, decision 11): its JSON answer, parsed by the
// meal plan.
func (a *app) readRecipe(ctx context.Context, recipe string, portions int) (string, error) {
	if a.agents == nil {
		return "", errors.New("no agents")
	}
	in := map[string]any{"adresse": recipe}
	if portions > 0 {
		in["portionen"] = portions
	}
	input, _ := json.Marshal(in)
	res, err := a.agents.CallByName(ctx, mealplan.Agent, input,
		agent.CallContext{Origin: agent.FromCode, Rights: agent.AllRights, Lang: string(a.lang)})
	if err != nil {
		return "", fmt.Errorf("%s for %s: %w", mealplan.Agent, recipe, err)
	}
	return res.Text, nil
}

// skillValue is a setting of a switched-on skill as Mira's configuration
// has it now ("" when not set).
func (a *app) skillValue(skill, name string) string {
	values := a.liveConfig().Skills.Enabled[skill]
	if v, ok := values[name]; ok && v != nil {
		return strings.TrimSpace(fmt.Sprint(v))
	}
	return ""
}
