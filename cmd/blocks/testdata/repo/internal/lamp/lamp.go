// Package lamp switches the lamp. It is a test's.
package lamp

const ToolName = "lamp_switch"

type InternalTool struct{ Name, Skill string }

type Finisher interface{}

func Tools(dyn string) []InternalTool {
	finishers := map[string]Finisher{"lamp.save": nil}
	finishers["lamp.more"] = nil
	_ = finishers
	return []InternalTool{
		{Name: ToolName, Skill: "licht"},
		{Name: "lamp_" + dyn},
	}
}
