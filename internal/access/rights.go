package access

import (
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"

	"github.com/miraassist/mira-app/internal/api"
)

// Right is a named permission of the service's interface; every route
// belongs to exactly one (docs/spec/permissions.md, decision 1).
type Right string

// The rights of the interface (docs/spec/permissions.md, The rights).
const (
	StatusRead        Right = "status.read"
	Conversation      Right = "conversation"
	MessagesSend      Right = "messages.send"
	QuietModeSet      Right = "quiet_mode.set"
	TasksJudge        Right = "tasks.judge"
	AgentsRun         Right = "agents.run"
	ModelsEvaluate    Right = "models.evaluate"
	ModelsGenerate    Right = "models.generate"
	ModelsComplete    Right = "models.complete"
	MailDeliver       Right = "mail.deliver"
	InboxDeliver      Right = "inbox.deliver"
	HARead            Right = "ha.read"
	HAAct             Right = "ha.act"
	SkillsConnect     Right = "skills.connect"
	SkillsReload      Right = "skills.reload"
	CompanionRegister Right = "companion.register"
	ServiceSetup      Right = "service.setup"
	ServiceBackup     Right = "service.backup"
	DiagnosticsRead   Right = "diagnostics.read"
	EvalReset         Right = "eval.reset"
	PageView          Right = "page.view"
	MeRead            Right = "me.read"
	MemoryOwn         Right = "memory.own"
	MemoryAll         Right = "memory.all"
	PlansOwn          Right = "plans.own"
	MessagesOwn       Right = "messages.own"
	VoiceOwn          Right = "voice.own"
	VoiceAll          Right = "voice.all"
	TasksManage       Right = "tasks.manage"
	SkillsTry         Right = "skills.try"
	ConfigEdit        Right = "config.edit"
	HAConfig          Right = "ha.config"
	MessagesAck       Right = "messages.ack"
	MemoryCompact     Right = "memory.compact"
	AccessManage      Right = "access.manage"
)

// AllRights are every right, in the order of the spec.
var AllRights = []Right{StatusRead, Conversation, MessagesSend, QuietModeSet, TasksJudge, AgentsRun, ModelsEvaluate,
	ModelsGenerate, ModelsComplete, MailDeliver, InboxDeliver, HARead, HAAct, SkillsConnect, SkillsReload,
	CompanionRegister, ServiceSetup, ServiceBackup, DiagnosticsRead, EvalReset, PageView, MeRead, MemoryOwn, MemoryAll,
	PlansOwn, MessagesOwn, VoiceOwn, VoiceAll, TasksManage, SkillsTry, ConfigEdit, AccessManage, HAConfig, MessagesAck,
	MemoryCompact}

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
var roleRights = map[string][]Right{
	RoleAdmin: AllRights,
	RoleUser: {StatusRead, Conversation, MeRead, MemoryOwn, PlansOwn, MessagesOwn, VoiceOwn, TasksJudge, AgentsRun,
		ModelsEvaluate, ModelsGenerate, MessagesSend, QuietModeSet, MessagesAck, MemoryCompact},
	RoleAutomation: {StatusRead, Conversation, MessagesSend, QuietModeSet, TasksJudge, AgentsRun, ModelsEvaluate,
		ModelsGenerate, MessagesAck, MemoryCompact},
	RoleVoice: {Conversation},
	RoleIntegration: {StatusRead, ServiceSetup, ServiceBackup, DiagnosticsRead, MailDeliver, SkillsConnect, HAConfig,
		// The options flow, which only an admin opens in Home Assistant.
		PageView, ConfigEdit},
	RolePartner:   {StatusRead},
	RoleCompanion: {StatusRead, CompanionRegister, SkillsReload, ModelsComplete},
	RoleInbox:     {InboxDeliver},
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
func Allows(roles []string, right Right) bool {
	for _, role := range roles {
		if slices.Contains(roleRights[role], right) {
			return true
		}
	}
	return false
}

// routeRights is every route's right, by its pattern (method and path as
// the route registers it).
var routeRights = map[string]Right{
	"GET /v1/status":                               StatusRead,
	"GET /v1/health":                               StatusRead,
	"GET /v1/whoami":                               StatusRead,
	"POST /v1/conversation":                        Conversation,
	"POST /v1/conversation/reset":                  Conversation,
	"POST /v1/messages":                            MessagesSend,
	"PUT /v1/quiet_mode":                           QuietModeSet,
	"POST /v1/assess":                              TasksJudge,
	"POST /v1/decide":                              TasksJudge,
	"POST /v1/check":                               TasksJudge,
	"POST /v1/agent":                               AgentsRun,
	"POST /v1/agent/result":                        AgentsRun,
	"POST /v1/agent/cancel":                        AgentsRun,
	"POST /v1/agent/skill":                         AgentsRun,
	"POST /v1/evaluate":                            ModelsEvaluate,
	"POST /v1/generate":                            ModelsGenerate,
	"POST /v1/complete":                            ModelsComplete,
	"POST /v1/mail":                                MailDeliver,
	"POST /v1/inbox/paperless":                     InboxDeliver,
	"GET /v1/ha/states/{entity_id}":                HARead,
	"POST /v1/ha/services/{domain}/{service}":      HAAct,
	"GET /v1/oauth/{skill}":                        SkillsConnect,
	"PUT /v1/oauth/{skill}/token":                  SkillsConnect,
	"POST /v1/skills/reload":                       SkillsReload,
	"PUT /v1/companions/{name}":                    CompanionRegister,
	"DELETE /v1/companions/{name}":                 CompanionRegister,
	"POST /v1/setup":                               ServiceSetup,
	"POST /v1/setup/probe":                         ServiceSetup,
	"POST /v1/setup/models":                        ServiceSetup,
	"GET /v1/setup/providers":                      ServiceSetup,
	"POST /v1/unpair":                              ServiceSetup,
	"POST /v1/cleanup":                             ServiceSetup,
	"GET /v1/backup":                               ServiceBackup,
	"POST /v1/restore":                             ServiceBackup,
	"GET /v1/diagnostics":                          DiagnosticsRead,
	"POST /v1/eval/reset":                          EvalReset,
	"GET /v1/ui/agents":                            PageView,
	"GET /v1/ui/agents/{id}":                       PageView,
	"GET /v1/ui/catalog":                           PageView,
	"GET /v1/ui/characters/start":                  PageView,
	"GET /v1/ui/characters/telegram_bots":          PageView,
	"GET /v1/ui/config":                            PageView,
	"GET /v1/ui/connections":                       PageView,
	"GET /v1/ui/diagnose":                          PageView,
	"GET /v1/ui/diagnostics":                       PageView,
	"GET /v1/ui/edit":                              PageView,
	"GET /v1/ui/entities":                          PageView,
	"GET /v1/ui/ha":                                PageView,
	"GET /v1/ui/schedules":                         PageView,
	"GET /v1/ui/tasks":                             PageView,
	"GET /v1/ui/tasks/{id}/log":                    PageView,
	"GET /v1/ui/urgent_calls":                      PageView,
	"GET /v1/ui/companions":                        PageView,
	"GET /v1/ui/me":                                MeRead,
	"GET /v1/ui/memory":                            MemoryOwn,
	"PUT /v1/ui/memory/{id}":                       MemoryOwn,
	"DELETE /v1/ui/memory/{id}":                    MemoryOwn,
	"GET /v1/ui/memory/export":                     MemoryOwn,
	"POST /v1/ui/memory/import":                    MemoryOwn,
	"POST /v1/ui/memory/compact":                   MemoryCompact,
	"GET /v1/ui/talking-points":                    MemoryAll,
	"DELETE /v1/ui/talking-points/{id}":            MemoryAll,
	"GET /v1/ui/learning-log":                      MemoryAll,
	"GET /v1/ui/plans":                             PlansOwn,
	"DELETE /v1/ui/plans/{id}":                     PlansOwn,
	"GET /v1/ui/messages":                          MessagesOwn,
	"POST /v1/ui/messages/{id}/ack":                MessagesAck,
	"GET /v1/ui/voice":                             VoiceAll,
	"GET /v1/ui/voice/{person}":                    VoiceOwn,
	"DELETE /v1/ui/voice/{person}":                 VoiceOwn,
	"POST /v1/ui/voice/{person}/enroll":            VoiceOwn,
	"DELETE /v1/ui/voice/{person}/enroll":          VoiceOwn,
	"POST /v1/ui/voice/{person}/assign":            VoiceOwn,
	"GET /v1/ui/voice/{person}/heard":              VoiceOwn,
	"DELETE /v1/ui/tasks/{id}":                     TasksManage,
	"POST /v1/ui/tasks/{id}/activate":              TasksManage,
	"POST /v1/ui/tasks/{id}/pause":                 TasksManage,
	"POST /v1/ui/tasks/{id}/try":                   TasksManage,
	"POST /v1/ui/skills/{skill}/tools/{tool}/try":  SkillsTry,
	"POST /v1/ui/skills/{skill}/setup/{tool}":      SkillsTry,
	"POST /v1/ui/schedules/{skill}/{name}/run":     SkillsTry,
	"POST /v1/ui/edit/skills/{name}/mcp-check":     SkillsTry,
	"POST /v1/ui/edit/model-check":                 SkillsTry,
	"POST /v1/ui/edit/model-list":                  SkillsTry,
	"POST /v1/ui/models/{name}/check":              SkillsTry,
	"PUT /v1/ui/config":                            ConfigEdit,
	"PUT /v1/ui/edit/agents/{name}":                ConfigEdit,
	"DELETE /v1/ui/edit/agents/{name}":             ConfigEdit,
	"PUT /v1/ui/edit/models/{name}":                ConfigEdit,
	"DELETE /v1/ui/edit/models/{name}":             ConfigEdit,
	"PUT /v1/ui/edit/skills/{name}":                ConfigEdit,
	"PUT /v1/ui/edit/getting-to-know":              ConfigEdit,
	"PUT /v1/ui/schedules/{skill}/{name}":          ConfigEdit,
	"PUT /v1/ui/skills/{skill}/jobs/{name}":        ConfigEdit,
	"DELETE /v1/ui/skills/{skill}/jobs/{name}":     ConfigEdit,
	"PUT /v1/ui/remote_address":                    ConfigEdit,
	"PUT /v1/ui/ha":                                HAConfig,
	"DELETE /v1/ui/ha":                             HAConfig,
	"POST /v1/ui/restart":                          ConfigEdit,
	"PUT /v1/ui/connections/{skill}":               ConfigEdit,
	"DELETE /v1/ui/connections/{skill}/token":      ConfigEdit,
	"GET /v1/ui/tokens":                            AccessManage,
	"POST /v1/ui/tokens":                           AccessManage,
	"DELETE /v1/ui/tokens/{id}":                    AccessManage,
	"GET /v1/ui/tokens/{id}/activity":              AccessManage,
	"GET /v1/ui/companions/requests":               AccessManage,
	"POST /v1/ui/companions/requests/{id}/allow":   AccessManage,
	"POST /v1/ui/companions/requests/{id}/decline": AccessManage,
	"GET /v1/ui/companion/{name}/{path...}":        AccessManage,
	"PUT /v1/ui/companion/{name}/{path...}":        AccessManage,
	"POST /v1/ui/companion/{name}/{path...}":       AccessManage,
	"DELETE /v1/ui/companion/{name}/{path...}":     AccessManage,
}

// RouteRights finds a request's right by the route it goes to. Built from
// every route the service has: a route that is not open and has no right is
// an error, so no route is ever without one (decision 1).
type RouteRights struct {
	mux    *http.ServeMux
	rights map[string]Right
	open   map[string]bool
}

// NewRouteRights maps routes to their rights; an error names every route
// that is not open and has none.
func NewRouteRights(routes []api.Route) (*RouteRights, error) {
	rr := &RouteRights{mux: http.NewServeMux(), rights: map[string]Right{}, open: map[string]bool{}}
	var missing []string
	seen := map[string]bool{}
	for _, r := range routes {
		p := r.Pattern()
		if seen[p] {
			continue
		}
		seen[p] = true
		switch right, ok := routeRights[p]; {
		case r.Open:
			rr.open[p] = true
		case ok:
			rr.rights[p] = right
		default:
			missing = append(missing, p)
			continue
		}
		rr.mux.Handle(p, http.NotFoundHandler())
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return nil, fmt.Errorf("routes without a right (docs/spec/permissions.md): %s", strings.Join(missing, ", "))
	}
	return rr, nil
}

// Of is the right of a request's route: open for a route that needs none,
// known false for a path no route serves (the mux answers it).
func (rr *RouteRights) Of(r *http.Request) (right Right, open, known bool) {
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
