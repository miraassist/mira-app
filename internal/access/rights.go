package access

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/api"
)

// The roles, fixed in the code (decision 2).
const (
	RoleAdmin       = "admin"
	RoleUser        = "user"
	RoleAutomation  = "automation"
	RoleVoice       = "voice"
	RoleIntegration = "integration"
	RolePartner     = "partner"
	RoleCompanion   = "companion"
	RoleInbox       = "inbox"
)

// roleRights are what each role may (docs/spec/permissions.md, The roles).
var roleRights = map[string][]api.Right{
	RoleAdmin: api.AllRights,
	RoleUser: {api.StatusRead, api.Conversation, api.MeRead, api.MemoryOwn, api.PlansOwn, api.MessagesOwn, api.VoiceOwn, api.TasksJudge, api.AgentsRun,
		api.ModelsEvaluate, api.ModelsGenerate, api.MessagesSend, api.QuietModeSet, api.JobsRun, api.MessagesAck, api.MemoryCompact},
	RoleAutomation: {api.StatusRead, api.Conversation, api.MessagesSend, api.QuietModeSet, api.JobsRun, api.TasksJudge, api.AgentsRun, api.ModelsEvaluate,
		api.ModelsGenerate, api.MessagesAck, api.MemoryCompact},
	RoleVoice: {api.Conversation},
	RoleIntegration: {api.StatusRead, api.ServiceSetup, api.ServiceBackup, api.DiagnosticsRead, api.MailDeliver, api.SkillsConnect, api.HAConfig,

		api.PageView, api.ConfigEdit},
	RolePartner:   {api.StatusRead},
	RoleCompanion: {api.StatusRead, api.CompanionRegister, api.SkillsReload, api.ModelsComplete},
	RoleInbox:     {api.InboxDeliver},
}

// bearerAlone are the roles whose tokens stay bearer tokens and cannot sign
// (decision 18).
var bearerAlone = []string{RolePartner, RoleInbox}

func init() { api.RolesOf = RolesWith }

// RolesWith are the roles that have a right, sorted, and whether one of
// them stays a bearer token (for the description, decision 21).
func RolesWith(right api.Right) (roles []string, bearer bool) {
	for role, rights := range roleRights {
		if slices.Contains(rights, right) {
			roles = append(roles, role)
			bearer = bearer || slices.Contains(bearerAlone, role)
		}
	}
	sort.Strings(roles)
	return roles, bearer
}

// Roles are the roles there are.
func Roles() []string {
	out := make([]string, 0, len(roleRights))
	for r := range roleRights {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

// KnownRole reports whether a role exists.
func KnownRole(role string) bool {
	_, ok := roleRights[role]
	return ok
}

// Allows reports whether any of the roles has the right (decision 3).
func Allows(roles []string, right api.Right) bool {
	for _, role := range roles {
		if slices.Contains(roleRights[role], right) {
			return true
		}
	}
	return false
}

// RouteRights finds a request's right by the route it goes to. Built from
// every route the service has, each naming its own right: a route that is
// neither open nor has a right, or is both, is an error, so no route is ever
// without one (decisions 1 and 20).
type RouteRights struct {
	mux    *http.ServeMux
	rights map[string]api.Right
	open   map[string]bool
}

// NewRouteRights maps routes to their rights; an error names every route
// that is neither open nor has a right, and every route that is both.
func NewRouteRights(routes []api.Route) (*RouteRights, error) {
	rr := &RouteRights{mux: http.NewServeMux(), rights: map[string]api.Right{}, open: map[string]bool{}}
	var missing, both []string
	seen := map[string]bool{}
	for _, r := range routes {
		p := r.Pattern()
		if seen[p] {
			continue
		}
		seen[p] = true
		switch {
		case r.Open && r.Right != "":
			both = append(both, p)
			continue
		case r.Open:
			rr.open[p] = true
		case r.Right != "":
			rr.rights[p] = r.Right
		default:
			missing = append(missing, p)
			continue
		}
		rr.mux.Handle(p, http.NotFoundHandler())
	}
	var problems []string
	if len(missing) > 0 {
		sort.Strings(missing)
		problems = append(problems, "routes without a right: "+strings.Join(missing, ", "))
	}
	if len(both) > 0 {
		sort.Strings(both)
		problems = append(problems, "routes both open and with a right: "+strings.Join(both, ", "))
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("%s (docs/spec/permissions.md, decision 20)", strings.Join(problems, "; "))
	}
	return rr, nil
}

// Of is the right of a request's route: open for a route that needs none,
// known false for a path no route serves (the mux answers it).
func (rr *RouteRights) Of(r *http.Request) (right api.Right, open, known bool) {
	_, pattern := rr.mux.Handler(r)
	if pattern == "" {
		return "", false, false
	}
	if rr.open[pattern] {
		return "", true, true
	}
	right, known = rr.rights[pattern]
	return right, false, known
}
