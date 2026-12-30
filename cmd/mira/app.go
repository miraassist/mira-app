package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/miraassist/mira-app/internal/a2a"
	"github.com/miraassist/mira-app/internal/access"
	"github.com/miraassist/mira-app/internal/agent"
	"github.com/miraassist/mira-app/internal/alarm"
	"github.com/miraassist/mira-app/internal/announce"
	"github.com/miraassist/mira-app/internal/backup"
	"github.com/miraassist/mira-app/internal/bulletins"
	"github.com/miraassist/mira-app/internal/calc"
	"github.com/miraassist/mira-app/internal/calendar"
	"github.com/miraassist/mira-app/internal/channels/haconv"
	"github.com/miraassist/mira-app/internal/clip"
	"github.com/miraassist/mira-app/internal/clock"
	"github.com/miraassist/mira-app/internal/companions"
	"github.com/miraassist/mira-app/internal/config"
	"github.com/miraassist/mira-app/internal/conversation"
	"github.com/miraassist/mira-app/internal/cookpage"
	"github.com/miraassist/mira-app/internal/deadline"
	"github.com/miraassist/mira-app/internal/decide"
	"github.com/miraassist/mira-app/internal/devices"
	"github.com/miraassist/mira-app/internal/diag"
	"github.com/miraassist/mira-app/internal/ha/assistprompt"
	"github.com/miraassist/mira-app/internal/ha/structure"
	"github.com/miraassist/mira-app/internal/ha/updates"
	"github.com/miraassist/mira-app/internal/ha/users"
	haws "github.com/miraassist/mira-app/internal/ha/ws"
	"github.com/miraassist/mira-app/internal/heard"
	"github.com/miraassist/mira-app/internal/history"
	"github.com/miraassist/mira-app/internal/hooks"
	"github.com/miraassist/mira-app/internal/i18n"
	"github.com/miraassist/mira-app/internal/inbox"
	"github.com/miraassist/mira-app/internal/language"
	"github.com/miraassist/mira-app/internal/learning"
	"github.com/miraassist/mira-app/internal/llm"
	"github.com/miraassist/mira-app/internal/mailcal"
	"github.com/miraassist/mira-app/internal/massapi"
	"github.com/miraassist/mira-app/internal/matter"
	"github.com/miraassist/mira-app/internal/mcp"
	"github.com/miraassist/mira-app/internal/mealplan"
	"github.com/miraassist/mira-app/internal/modelusage"
	"github.com/miraassist/mira-app/internal/modelwatch"
	"github.com/miraassist/mira-app/internal/music"
	"github.com/miraassist/mira-app/internal/notifier"
	"github.com/miraassist/mira-app/internal/oauth"
	"github.com/miraassist/mira-app/internal/phone"
	"github.com/miraassist/mira-app/internal/picture"
	"github.com/miraassist/mira-app/internal/places"
	"github.com/miraassist/mira-app/internal/profile"
	"github.com/miraassist/mira-app/internal/programs"
	"github.com/miraassist/mira-app/internal/prompt"
	"github.com/miraassist/mira-app/internal/question"
	"github.com/miraassist/mira-app/internal/radio"
	"github.com/miraassist/mira-app/internal/releasewatch"
	"github.com/miraassist/mira-app/internal/removal"
	"github.com/miraassist/mira-app/internal/routes"
	"github.com/miraassist/mira-app/internal/satellite"
	"github.com/miraassist/mira-app/internal/setup"
	"github.com/miraassist/mira-app/internal/signin"
	"github.com/miraassist/mira-app/internal/skillha"
	"github.com/miraassist/mira-app/internal/skills"
	"github.com/miraassist/mira-app/internal/skillsource"
	"github.com/miraassist/mira-app/internal/speakerid"
	"github.com/miraassist/mira-app/internal/store"
	"github.com/miraassist/mira-app/internal/tasks"
	"github.com/miraassist/mira-app/internal/telemetry"
	"github.com/miraassist/mira-app/internal/threads"
	"github.com/miraassist/mira-app/internal/timer"
	"github.com/miraassist/mira-app/internal/todo"
	"github.com/miraassist/mira-app/internal/tools"
	"github.com/miraassist/mira-app/internal/ui"
	"github.com/miraassist/mira-app/internal/urgentcall"
	"github.com/miraassist/mira-app/internal/usage"
	"github.com/miraassist/mira-app/internal/voicemail"
	"github.com/miraassist/mira-app/internal/waiting"
	"github.com/miraassist/mira-app/internal/watch"
	"github.com/miraassist/mira-app/internal/weather"
	"github.com/miraassist/mira-app/internal/websearch"
	"github.com/miraassist/mira-app/internal/wifi"
	"github.com/miraassist/mira-app/internal/zigbee"
)

// app is the wired service. Fields are nil for disabled parts.
type app struct {
	// releases is the newest release from GitHub (docs/spec/service-update.md); nil when not read.
	releases *releasewatch.Watch
	// bulletins are the news from mira-assist.com (docs/spec/bulletins.md);
	// nil when not read.
	bulletins *bulletins.Watch
	// integrationVersion is the version the integration named with its last
	// status call, for the bulletins.
	integrationVersion atomic.Value
	// fritzVersion is Mira FRITZ!Box's version from the same call,
	// speakerIDVersion speaker-id's from its /api/version (step 5).
	fritzVersion     atomic.Value
	speakerIDVersion atomic.Value
	speakerIDOld     atomic.Bool
	// urgentCalls phone the persons for an urgent message nobody
	// acknowledged (docs/spec/urgent-calls.md).
	urgentCalls *urgentcall.Calls
	// ring keeps the warnings and errors since the start, startedAt is when
	// (docs/spec/diagnostics.md).
	ring      *diag.Ring
	startedAt time.Time
	// places are where the characters stand (docs/spec/characters.md).
	places *characterPlaces
	// reader lets the skills' Starlark tools read Mira's read-only tools
	// (docs/spec/api-tools.md, decision 19), once the registry exists.
	reader starlarkReader
	cfg    config.Config
	// configPath is the mira.yaml the page edits (edit.go); empty for the
	// commands that do not serve the page.
	configPath string
	edit       *editor
	// phonebook is the FRITZ!Box's, while the skill telefon is on.
	phonebook *phone.Book
	// voicemail is the FRITZ!Box's answering machine (skill anrufbeantworter).
	voicemail *voicemail.Machine
	// devices holds each thread's device of the skill geraet-einbinden;
	// zigbee adds Zigbee devices by voice (docs/spec/device-onboarding.md);
	// found notices what Home Assistant found (docs/spec/found-devices.md).
	devices *devices.Core
	zigbee  *zigbee.Pairing
	matter  *matter.Onboarding
	found   *devices.Found
	// started says once that Mira started (docs/spec/editing.md, decision 10).
	started startSignal
	wifi    *wifi.Onboarding
	waiting *waiting.Waiting
	// clip plays clip_play's clips at the satellites (docs/spec/music-quiz.md).
	clip *clip.Player
	// timers are the sleep timers; set after the connection to Home
	// Assistant starts, whose every (re)connect has them looked at again.
	timers atomic.Pointer[timer.Timers]
	alarms atomic.Pointer[alarm.Alarms]
	// phoneWatch keeps Mira FRITZ!Box's two sensors while watchPhone runs.
	phoneMu    sync.Mutex
	phoneWatch *haws.StateWatch
	log        *slog.Logger
	tel        *telemetry.Provider
	store      *store.Store
	// tokens are the named access tokens beside the integration's
	// (docs/spec/access-tokens.md).
	tokens *access.Keeper
	// inboxOldToken: mira.yaml still has the skill paperless's inbox_token
	// (docs/spec/permissions.md, decision 12), a repair.
	inboxOldToken bool
	// haUsers are Home Assistant's users, for signed calls (docs/spec/permissions.md).
	haUsers *users.Users
	llm     *llm.Client
	// langs says which language applies when; lang is the one at the start,
	// for what only the model reads.
	langs *language.Resolver
	lang  i18n.Lang
	// serverLang is Home Assistant's server language at the start
	// (docs/spec/i18n.md, decisions 13 and 14); empty in tests.
	serverLang i18n.Lang
	// haVersion is Home Assistant's version at the start, "" when it could
	// not be read (docs/spec/usage-reports.md).
	haVersion string
	// usage counts the turns and sends the usage reports while the owner
	// agrees (docs/spec/usage-reports.md).
	usage *usage.Reporter
	// usageSends is false when usage_reports.url is no address.
	usageSends bool
	// modelUsage adds up the tokens of the model entries' calls
	// (docs/spec/model-usage.md).
	modelUsage *modelusage.Counter
	// country is Home Assistant's country at the start, two capital
	// letters; empty when it could not be read (docs/spec/i18n.md, step 8).
	country string
	// agents is the runtime of Mira's agents (docs/spec/agents.md).
	agents *agent.Runtime
	// calendar reads and changes Home Assistant's calendars.
	calendar *calendar.Calendar
	todo     *todo.Todo
	// deadlines are the skill fristen's part (docs/spec/deadlines.md).
	deadlines *deadline.Deadlines
	questions *question.Questions
	// mail keeps the mail calendars (mail.go); nil without a mail skill.
	mail *mailcal.Service
	// inbox is Mira's inbox in Paperless (docs/spec/inbox.md); nil when off.
	inbox *inbox.Service
	// haFromSetup: the Home Assistant token came from the integration's
	// setup; only then is a refused token the integration's repair.
	haFromSetup bool
	// mainMoveErr: the setup's model of before could not move into
	// mira.yaml (docs/spec/main-in-file.md, decision 3); a problem, and the
	// page keeps main read only.
	mainMoveErr error
	// pairing: Home Assistant pairs with a code (the token is the service's
	// own).
	pairing bool
	// models are the further models by name (config.Models).
	models map[string]*llm.Client
	skills *skills.Set
	// runner runs the skills' schedules and Mira's own (docs/spec/schedules.md).
	runner *skills.Runner
	// homeCache keeps the house's location for skills (home.go).
	homeCache homeCache
	// targetSkills are the skills with a target (they run as threads, not
	// in skills); their agents count as every skill's.
	targetSkills []skills.Skill
	// problems are the skills that did not start, as the user can read them.
	problems []haconv.Problem
	// hooks decide on the model's tool calls (docs/spec/hooks.md), the guard
	// carries out their verdict.
	hooks *hooks.Engine
	guard *tools.Guard
	// askingDevices are the asking devices last seen in the structure.
	askingDevices []string
	tasks         *tasks.Manager
	// watch brings Mira's blueprints into Home Assistant
	// (docs/spec/device-watch.md).
	watch *watch.Blueprints
	// skillHA brings the skills' blueprints and automations into Home
	// Assistant at the start (docs/spec/skill-files.md); skillsOn are the
	// skills it does it for, the switched-on ones that loaded.
	skillHA  *skillha.Sync
	skillsOn []skills.Skill
	// removal cleans up Home Assistant when the integration is removed
	// (docs/spec/removal.md); one cleanup at a time.
	removal *removal.Cleaner
	// tools is the registry of the conversation's tools; the skills'
	// script tools join it once Home Assistant is connected
	// (docs/spec/skill-files.md, decision 27).
	tools *tools.Registry
	// skillRoots are where skills are found: the skill directories, then
	// a skill source's skills in memory (docs/spec/skill-source.md).
	skillRoots []skills.Root
	// watchWaiter follows the devices whose watch offer waits for their next
	// run.
	watchWaiter *watch.Waiter
	// threads runs threads ("Vorgänge"): concerns over several turns.
	threads *threads.Manager
	// people are Home Assistant's persons (people.go).
	people people
	// speaker asks who said a satellite turn's text; nil without
	// speaker_id (docs/spec/speaker-id.md).
	speaker *speakerid.Client
	// runCtx is run's context, for restarts from background work.
	runCtx context.Context
	// haUserID is the service's Home Assistant user, read once (haUser).
	haUserMu sync.Mutex
	haUserID string
	// notifier is the running notifier, replaced when the UI restarts it;
	// guarded by proactiveMu.
	notifier *notifier.Notifier
	ha       *haws.Client
	// recorder is how long Home Assistant's recorder keeps, as the
	// integration told it last (docs/spec/routines.md, decision 29).
	recorder recorderKeeps
	// routineNight is the last search's dossiers, for routine_found.
	routineNight routineNight
	// routineTaskHooks replace Mira's tasks for the routines' offer in
	// tests.
	routineTaskHooks routineTasks
	structure        *structure.Cache
	// pictures draws and shows pictures (docs/spec/pictures.md).
	pictures *picture.Drawer
	// cookPages shows the cooking page on TECHO5 devices
	// (docs/spec/techo5-cooking.md).
	cookPages *cookpage.Pages
	// serviceCache keeps Home Assistant's actions (lookup.go).
	serviceCache serviceCache
	assist       *assistprompt.Cache
	// mcpStarted says the first round of connects (mcp.Start) is through:
	// only then does a connection of Home Assistant wake its MCP server, so
	// the start does not connect it twice (docs/spec/context.md, 1.2).
	mcpStarted atomic.Bool
	// toolsChanged is knocked on when the MCP host's tools change (a server
	// came); the inbox waits on it for its server (docs/spec/inbox.md, step 4).
	toolsChanged chan struct{}
	mcp          *mcp.Host
	oauth        *oauth.Manager
	signin       *signin.Manager
	// programs gets the programs skills bring (docs/spec/skill-programs.md).
	programs *programs.Manager
	remote   *a2a.Host // the skills' remote agents (docs/spec/remote-agents.md)
	// clock is what the service's own loops and waits wait on; nil is the
	// real one (docs/spec/tests.md, rule 2).
	clock  clock.Clock
	engine *conversation.Engine

	// live is the config the proactive parts run with: mira.yaml, what the
	// page saved into it since, and what Home Assistant sent, held in
	// memory only (docs/spec/editing.md, Settings sections). haSent says
	// the integration sent its settings since the start; haManaged that it
	// still manages them.
	liveMu    sync.Mutex
	live      config.Config
	haSent    bool
	haManaged bool
	// proactive runs the notifier; the UI restarts it.
	proactiveMu     sync.Mutex
	proactiveCancel context.CancelFunc
	proactiveWG     sync.WaitGroup
	// notifyShared is what the notifiers share across a restart: their
	// deliveries run on the service's life (docs/spec/messages.md).
	notifyShared *notifier.Shared
	// restartMu holds a whole start or restart of the notifier (stop, wait,
	// start), so two never interleave; proactiveOn says the first start ran
	// (never in an eval), guarded by it.
	restartMu sync.Mutex
	// restartAsked is closed once a restart is asked for while run serves:
	// run stops as at a stop and main starts anew (docs/spec/companions.md,
	// decision 62).
	restartAsked chan struct{}
	// learning keeps the learning log (docs/spec/getting-to-know.md); talk
	// gives the voice turns their talking points, while it is on.
	learning    *learning.Log
	talk        *learning.Talk
	restartOnce sync.Once
	proactiveOn bool

	// background holds goroutines started by build, stopped through ctx.
	background sync.WaitGroup
	warmup     func(reason string)
}

type buildOptions struct {
	// pairing lets Home Assistant pair with a code; prepared by prepare.
	pairing bool
	// configPath is the mira.yaml the page edits; empty: no editing.
	configPath string
	// haFromSetup: the Home Assistant token came from the integration's
	// setup (prepared.haFromSetup).
	haFromSetup bool
	// mainMoveErr is prepared.mainMoveErr.
	mainMoveErr error
	// logTo is where the log goes (prepared.logTo); standard error when nil.
	logTo io.Writer
}

// build wires everything that both run and chat need, and connects to Home
// Assistant and the MCP servers. Long-running loops it starts end with ctx.
func build(ctx context.Context, cfg config.Config, opts buildOptions) (*app, error) {
	tel, err := telemetry.Setup(ctx, telemetry.Options{
		ServiceName: cfg.Telemetry.ServiceName, Version: version,
		OTLPEndpoint: otlpEndpoint(cfg.Telemetry.OTLPEndpoint), LogLevel: cfg.Telemetry.LogLevel, LogTo: opts.logTo,
		LogFile: cfg.Telemetry.LogFile, CaptureContent: cfg.Telemetry.CaptureContent,
	})
	if err != nil {
		return nil, err
	}
	// The warnings and errors also go into the ring of the diagnostics
	// (docs/spec/diagnostics.md, decision 6).
	ring := diag.NewRing()
	tel.Logger = slog.New(ring.Handler(tel.Logger.Handler()))
	slog.SetDefault(tel.Logger)
	if tel.LogFileErr != nil {
		tel.Logger.Warn("log file cannot be opened; the log goes to standard error only",
			"file", cfg.Telemetry.LogFile, "error", tel.LogFileErr)
	}
	a := &app{restartAsked: make(chan struct{}), ring: ring, startedAt: clock.Or(nil).Now(), places: newCharacterPlaces(), cfg: cfg, log: tel.Logger, tel: tel, warmup: func(string) {}, pairing: opts.pairing, configPath: opts.configPath, haFromSetup: opts.haFromSetup,
		mainMoveErr: opts.mainMoveErr, speaker: speakerid.New(cfg.SpeakerID.URL, cfg.SpeakerID.Token)}

	a.store, err = store.Open(ctx, store.Options{Path: cfg.Store.Path})
	if err != nil {
		return nil, err
	}
	if a.tokens, err = access.New(ctx, a.store, cfg.Server.Token, tel.Logger); err != nil {
		return nil, err
	}
	// Messages of the form before kinds are dropped, not carried over
	// (docs/spec/messages.md, decision 15).
	if n, err := a.store.DropOldFormMessages(ctx); err != nil {
		a.log.Warn("could not drop the messages of the old form; they stay and are delivered as before", "error", err)
	} else if n > 0 {
		a.log.Info("messages of the form before kinds dropped at the update", "messages", n)
	}
	// The config as it runs: the file; what Home Assistant sends comes
	// after the start. Read from the start, by the web search switch too.
	a.live = cfg
	// What only the model reads (tool descriptions) is built once, in the
	// language last spoken; what is said follows each turn, area or person
	// (docs/spec/language.md).
	a.langs = newLanguages(cfg, a.store, a.log)
	a.lang = a.langs.Last(ctx)
	// Home Assistant's server language, read once at the start: what Mira
	// writes into Home Assistant and her repairs (docs/spec/i18n.md,
	// decisions 13 and 14).
	a.serverLang = a.langs.Server(ctx)
	// Home Assistant's country, read once at the start (decision 15).
	a.country, a.haVersion = haCountry(ctx, cfg.HA, a.log)

	// The hooks decide on the model's tool calls (docs/spec/hooks.md); the
	// household's own are in hooks/ next to mira.yaml, read at the start.
	a.hooks = hooks.Load(hooksDir(opts.configPath), a.lang, a.log)
	if unread := cfg.Security.Unread(); len(unread) > 0 {
		a.log.Warn("settings no longer read", "section", "security", "keys", strings.Join(unread, ","),
			"instead", `default/critical.star, the label "Mira: nachfragen", or hooks/critical.star`)
	}

	// The models signed in with a subscription take their token from the
	// sign-ins (docs/spec/subscription-sign-in.md).
	var subscribed []string
	for name, m := range cfg.Models {
		if m.APIKey == config.TokenSubscription {
			subscribed = append(subscribed, name)
		}
	}
	a.signin = signin.New(ctx, signin.Options{Store: a.store, Secrets: config.DefaultSecrets(), Log: a.log}, subscribed)
	a.modelUsage = modelusage.New(a.store, a.clock, time.Local, a.log)
	a.models = map[string]*llm.Client{}
	for name, m := range cfg.Models {
		a.models[name] = a.modelClient(name, m, tel)
	}
	a.llm = a.models[config.MainModel]

	// The goals Mira works towards in threads come as skills too and are
	// on when their folder is there (builtinTargets), as is the skill
	// nachdenken (builtinSkills), unless mira.yaml switches one off
	// (enabled: false), for a replacement of one's own.
	enabled := map[string]map[string]any{}
	for name, settings := range cfg.Skills.Enabled {
		enabled[name] = settings
	}
	// The skill source's skills, once at the start, in memory only, after
	// the skill directories (docs/spec/skill-source.md, B).
	a.skillRoots = skills.Roots(cfg.Skills.Dirs)
	var sourceProblems []skills.Problem
	if cfg.Skills.Source.URL != "" {
		var root *skills.Root
		root, sourceProblems = skillsource.Load(ctx, skillsource.Options{Source: cfg.Skills.Source, Version: version, Logger: a.log})
		if root != nil {
			a.skillRoots = append(a.skillRoots, *root)
		}
	}
	// Every registered companion is a skill source of its own, asked side by
	// side (docs/spec/companions.md, decisions 22 to 25).
	list, err := a.store.Companions(ctx)
	if err != nil {
		a.log.Error("the companions could not be read; mira starts without their skills and speaker recognition", "error", err)
	}
	// Speaker recognition from mira.yaml, else from a companion (decisions 40 to 44).
	if u, t := speakerSource(a.log, cfg.SpeakerID, list); u != "" {
		a.speaker = speakerid.New(u, t)
	}
	if len(list) > 0 {
		cs := make([]skillsource.Companion, len(list))
		for i, c := range list {
			cs[i] = skillsource.Companion{Name: c.Name, Title: c.Title, URL: c.URL, Token: c.Token}
		}
		roots, problems := skillsource.LoadCompanions(ctx, cs, skillsource.Options{Version: version, Logger: a.log})
		a.skillRoots = append(a.skillRoots, roots...)
		sourceProblems = append(sourceProblems, problems...)
	}
	for _, name := range alwaysOn() {
		if _, ok := enabled[name]; !ok && !cfg.Skills.Off[name] && skills.Exists(cfg.Skills.Dirs, name) {
			enabled[name] = nil
		}
	}
	// A companion's skills (a tier) are on whenever they are loaded
	// (docs/spec/companions.md, decision 28).
	addTiered(enabled, a.skillRoots, cfg.Skills.Off, a.log)
	// A skill that cannot start is left out and reported (log, and the
	// integration shows it as a repair); the service starts all the same.
	// A skill's program and its own folder live beside mira.yaml
	// (docs/spec/skill-programs.md, decision 1).
	var skillOpts skills.Options
	if opts.configPath != "" {
		base := filepath.Dir(opts.configPath)
		skillOpts = skills.Options{DataRoot: filepath.Join(base, "skill-data"), ProgramRoot: filepath.Join(base, "programs")}
	}
	all, problems := skills.LoadWith(a.skillRoots, enabled, skillOpts)
	problems = append(sourceProblems, problems...)
	a.skillsOn = all
	// A skill may bring its MCP server (docs/spec/skill-mcp.md): it is
	// connected as the others, its tools come only with the skill.
	servers := append([]config.MCPServer(nil), cfg.MCPServers...)
	for _, sk := range all {
		if sk.MCP != nil {
			servers = append(servers, *sk.MCP)
		}
	}
	a.toolsChanged = make(chan struct{}, 1)
	// The skills' connections (docs/spec/oauth.md): a change connects or
	// drops the skill's server at once.
	a.oauth, err = oauth.New(ctx, oauth.Options{Store: a.store, Secrets: config.DefaultSecrets(), Skills: all, Version: version,
		Logger: a.log, OnChange: func(skill string) {
			if a.mcp != nil {
				go a.mcp.Reconnect(context.WithoutCancel(ctx), skill)
			}
		}})
	if err != nil {
		return nil, err
	}
	a.mcp = mcp.New(mcp.Options{
		Servers: servers, Logger: a.log, Version: version, Connections: a.oauth,
		// A skill's server waits for its program's download (set up below,
		// before the host starts; docs/spec/skill-programs.md, The program).
		Loading:       func(skill string) bool { return a.programs != nil && a.programs.Loading(skill) },
		ReadOnlyTools: cfg.Security.ReadOnlyTools,
		// An intent answer of Home Assistant where only an area "succeeded"
		// is an error (docs/spec/intent-results.md).
		IntentServer: haServer,
		// Home Assistant's tools as each asking device would get them (the
		// timers exist only for those that have them): the satellites, the
		// companion apps, and every other device that asked
		// (docs/spec/context.md, 1.1).
		Devices: func() []string {
			var devices []string
			if a.structure != nil {
				devices = slices.Clone(a.structure.Snapshot().AskingDevices)
			}
			if a.assist != nil {
				for _, d := range a.assist.Asked() {
					if !slices.Contains(devices, d) {
						devices = append(devices, d)
					}
				}
			}
			return devices
		},
		OnChange: func(tools []mcp.Tool) {
			a.log.Info("tool list changed", "tools", len(tools))
			// The inbox catches up once its server is there
			// (docs/spec/inbox.md, step 4).
			select {
			case a.toolsChanged <- struct{}{}:
			default:
			}
			a.warmup("tools_changed")
			// Also after a reconnect: the prompt may have changed meanwhile.
			if a.assist != nil {
				a.assist.Trigger(ctx)
			}
		},
	})
	// The skills' programs: one that is there starts with its server; the
	// others are downloaded in the background and their server connected
	// then (docs/spec/skill-programs.md).
	if skillOpts.ProgramRoot != "" {
		var progs []skills.Program
		for _, sk := range all {
			if sk.Program != nil && sk.MCP != nil && sk.MCP.Command == filepath.Join(skillOpts.ProgramRoot, sk.Program.FileName()) {
				progs = append(progs, *sk.Program)
			}
		}
		a.programs = programs.New(skillOpts.ProgramRoot, a.log)
		a.programs.Start(context.WithoutCancel(ctx), progs, func(skill string) {
			a.mcp.Reconnect(context.WithoutCancel(ctx), skill)
		})
	}
	// Built before Home Assistant connects: the structure cache's change
	// handler refreshes it.
	// Layer 4 is Home Assistant's prompt from the MCP server "ha"; nothing
	// replaces it (docs/spec/context.md, 1.2).
	a.assist = assistprompt.New(assistprompt.Options{
		Source: a.mcp, Server: haServer,
		Devices: func() []string {
			if a.structure == nil {
				return nil
			}
			return a.structure.Snapshot().AskingDevices
		},
		// A device that asked without being known lists its tools too.
		OnAsked: func() {
			if a.mcp != nil {
				go a.mcp.Refresh(context.WithoutCancel(ctx))
			}
		},
		Interval: cfg.HA.AssistPromptRefresh.Duration(), Logger: a.log,
		OnChange: func() { a.warmup("structure_changed") },
	})
	if err := a.startHA(ctx); err != nil {
		return nil, err
	}

	if err := a.mcp.Start(ctx); err != nil {
		// Not fatal: the service still talks, and Run keeps retrying.
		a.log.Error("no mcp server reachable; the service has no house tools until one comes up", "error", err)
	}
	// From here a connection of Home Assistant wakes its server.
	a.mcpStarted.Store(true)
	a.goRun(ctx, "mcp", a.mcp.Run)
	a.startReleaseWatch(ctx)
	a.startBulletins(ctx)

	if _, err := a.assist.Refresh(ctx); err != nil {
		a.log.Error("no house structure: home assistant's prompt is missing; mira does not answer until it comes", "error", err)
	}
	a.goRun(ctx, "assist-prompt", a.assist.Run)

	snapshot := a.structure.Snapshot
	internal := tools.Internal(a.lang, a.store)
	internal = append(internal, tools.Reminders(tools.ReminderOptions{
		Lang: a.lang, Store: a.store,
		Persons: a.persons,
		Places:  a.messagePlaces,
		Choice:  a.reminderChoice,
		AreaName: func(id string) string {
			if name := a.structure.Snapshot().AreaNames[id]; name != "" {
				return name
			}
			return id
		},
	})...)
	// The calculator (docs/spec/calculating.md): arithmetic and dates of a
	// person's question, worked out in code.
	internal = append(internal, calc.New(calc.Options{Lang: a.lang, Clock: a.clock}).Tool())
	// A person's two switches of getting to know (docs/spec/getting-to-know.md,
	// decision 23), while it is on.
	internal = append(internal, gettingToKnowTools(cfg, a.lang, a.store)...)
	// The answering machine at the satellite (docs/spec/voicemail.md).
	a.voicemail = a.newVoicemail()
	internal = append(internal, a.voicemail.Tools()...)
	// Taking devices in by voice: Zigbee (docs/spec/device-onboarding.md)
	// and what Home Assistant found (docs/spec/found-devices.md).
	a.devices = a.newDeviceCore()
	a.waiting = a.newWaiting()
	a.zigbee = a.newZigbee()
	a.matter = a.newMatter()
	a.found = a.newFound()
	internal = append(internal, a.devices.Tools()...)
	internal = append(internal, a.zigbee.Tools()...)
	internal = append(internal, a.matter.Tools()...)
	internal = append(internal, a.found.Tools()...)
	// And Wi-Fi devices into the Wi-Fi (docs/spec/wifi-onboarding.md).
	a.wifi = a.newWifi()
	internal = append(internal, a.wifi.Tools()...)
	if a.devicesOn() && a.ha != nil {
		a.goRun(ctx, "found-devices", a.found.Run)
		a.wifi.Start(ctx)
	}
	// Home Assistant's calendars, read the way Mira decides
	// (docs/spec/calendar.md).
	a.calendar = calendar.New(calendar.Options{HAURL: cfg.HA.URL, Token: cfg.HA.Token, Lang: a.lang,
		Calendars: a.calendarList, Delete: a.deleteEvent, Owners: a.calendarOwners, PersonNamed: a.personNamed, Act: a.callAction, Logger: a.log})
	internal = append(internal, a.calendarTools()...)
	// Home Assistant's to-do lists beside its Assist tools: the building
	// block todo.create (docs/spec/todo-due.md).
	a.todo = todo.New(todo.Options{Lang: a.lang, Lists: a.todoLists, Owners: a.listOwners, Act: a.callAction,
		Items: a.todoItems, Logger: a.log})
	internal = append(internal, a.todo.DueTool(a.lang, "briefing"))
	// Going through a list (docs/spec/list-walk.md): its plan thread is
	// looked up when used, the threads are built after the tools.
	internal = append(internal, a.todo.WalkTool(a.lang, todo.WalkOptions{All: a.todoAll,
		SetPlan:  a.walkPlan,
		PlanText: a.walkPlanText,
		Finish:   a.walkFinish}))
	// Deadlines (docs/spec/deadlines.md): the skill fristen's tools; its
	// threads' manager is bound late, as it is built after the tools.
	a.deadlines = deadline.New(deadline.Options{Lang: a.lang, Clock: a.clock, Logger: a.log, Store: a.store,
		Threads: lateThreads{a}, Create: a.todo.Create, Act: a.callAction})
	internal = append(internal, a.deadlines.Tools()...)
	// Questions of an automation (docs/spec/automation-question.md): the
	// skill frage's tool.
	a.questions = a.newQuestions()
	internal = append(internal, a.questions.Tools()...)
	// Routines (docs/spec/routines.md, step 3): the nightly job's tools.
	internal = append(internal, a.routineTools()...)
	// The meal plan (docs/spec/meal-plan.md): the skill essensplan's tools
	// over the calendar named Essensplan; its recipes are read in the
	// background for the service's lifetime (ctx), not the turn's.
	internal = append(internal, mealplan.New(mealplan.Options{Lang: a.lang, Clock: a.clock, Logger: a.log, Base: ctx,
		Calendars: a.calendarList, Events: a.calendar.Events, Create: a.calendar.Create, Delete: a.deleteEvent,
		ReadRecipe: a.readRecipe, Lists: a.todoLists, Items: a.todoItems, Act: a.callAction,
		ListName: func() string { return a.skillValue("rewe", "liste") },
		// The recipe's title and picture on the plan of kochen, for the
		// cooking page (docs/spec/techo5-cooking.md, decisions 14 and 15).
		Recipe: func(ctx context.Context, inv tools.Invocation, title, picture string) {
			a.threads.SetRecipe(ctx, inv, mealplan.CookSkill, title, picture)
		}}).Tools()...)
	// The weather forecast of Home Assistant (docs/spec/weather.md): the
	// skill wetter's tool.
	internal = append(internal, weather.New(weather.Options{Lang: a.lang, Clock: a.clock, Logger: a.log,
		Entities: a.weatherEntities, Forecast: a.weatherForecast}).Tool())
	// Mira's inbox (docs/spec/inbox.md): its items become threads of the
	// skills that take their kinds (termin, todo).
	a.inbox = a.newInbox(cfg, all)
	bound := boundSkills(internal, all)
	var loaded, targets, usable []skills.Skill
	var targetNames []string
	for _, sk := range all {
		// A skill that must run locally does not start on a cloud model
		// (docs/spec/models.md, Privacy as a rule).
		if name, model, privacy := notLocal(cfg, sk); name != "" {
			problems = append(problems, skills.NewProblem(sk.Name, skills.KindNotLocal, name, model, privacy))
			continue
		}
		usable = append(usable, sk)
		if sk.Target != nil {
			targets = append(targets, sk)
			targetNames = append(targetNames, sk.Name)
		}
		// A skill that only instructs the inbox's reading is no skill of
		// the conversation (docs/spec/inbox.md, decision 30).
		if sk.Inbox != nil && sk.Target == nil {
			continue
		}
		if sk.Target == nil || bound[sk.Name] {
			loaded = append(loaded, sk)
		}
	}
	// Which skill takes which kind of message (docs/spec/messages.md,
	// decision 33): at most one switched-on skill per kind; two make it
	// nobody's until one is switched off.
	takers, clash := kindTakers(usable)
	for _, c := range clash {
		problems = append(problems, skills.NewProblem(c.skill, skills.KindTakesTwice, c.kind, c.other))
		a.log.Warn("two switched-on skills take the same kind of message; neither takes it", "kind", c.kind,
			"skill", c.skill, "other", c.other)
	}
	store.SetTakers(takers)
	// The skills' remote agents (docs/spec/remote-agents.md): their cards
	// are read in the background, and read again while they cannot be.
	a.remote = a2a.New(a2a.Options{Skills: usable, ServerURL: cfg.Server.URL, Connections: a.oauth, Logger: a.log,
		Runs: a.store, Deliver: a.remoteDelivered, Ask: a.remoteAsked})
	a.goRun(ctx, "remote-agents", a.remote.Run)
	a.skills = &skills.Set{Lang: a.lang, Skills: loaded, Targets: targetNames, OnOpen: a.store.AddSessionSkill, Home: a.home,
		Connection: a.oauth.State}
	internal = append(internal, a.skills.Tools()...)
	// random_pick draws from the axes of every skill, those with a target too
	// (docs/spec/random-pick.md).
	internal = append(internal, skills.RandomTools(a.lang, usable)...)
	// The skills' tools in tools.star (docs/spec/api-tools.md).
	// mira.turn() finds the speaker's own calendar and list
	// (docs/spec/day-overview.md, decision 1).
	a.reader.speaker = a.turnSpeaker
	a.reader.foreign = a.foreignCalendars
	internal = append(internal, skills.StarlarkTools(starlarkSkills(loaded, targets), a.oauth, &a.reader, a.log)...)
	for _, sk := range loaded {
		a.log.Info("skill enabled", "skill", sk.Name, "schedules", len(sk.Schedules))
		// A scheduled job that is wrong does not run; the skill does
		// (docs/spec/scheduled-jobs.md, Errors).
		for _, sc := range sk.Schedules {
			if sc.Issue != nil {
				p := *sc.Issue
				p.Skill = sk.Name
				problems = append(problems, p)
				a.log.Warn("a scheduled job does not run", "skill", sk.Name, "job", sc.Name, "problem", p.Text(i18n.EN))
			}
		}
	}
	// Mails that announce something with a time, kept in a calendar
	// (docs/spec/mail-calendar.md); the mail skills say what to read.
	if apps := mailApps(loaded); len(apps) > 0 {
		a.mail = mailcal.New(mailcal.Options{Calendar: mailCalendar{a}, Model: a.mailRead(), Matcher: a.mailMatch(),
			Apps: func() map[string]mailcal.App { return apps }, Lang: a.lang, Logger: a.log})
		a.log.Info("mail calendar on", "apps", a.mail.AppNames())
	}
	// Mira's own web search (docs/spec/web-search.md); switched in the
	// integration's options, so it is asked at every turn.
	internal = append(internal, websearch.New(websearch.Options{Lang: a.lang, Logger: a.log,
		Enabled: func() bool { return a.liveConfig().WebSearch.Enabled }}).Tools()...)
	internal = append(internal, tools.MessagesRead(a.lang, a.readMessages))
	internal = append(internal, tools.MessagesList(a.lang, a.openMessages))
	internal = append(internal, tools.MessageAck(a.lang, a.openMessages, a.store))
	// Questions about the past, from Home Assistant's recorder
	// (docs/spec/history.md).
	if a.ha != nil {
		internal = append(internal, history.New(history.Options{Lang: a.lang, Source: a.ha,
			Structure: a.structure.Snapshot}))
	}
	// Rules Mira writes and manages on request, with the skill "regel"
	// (docs/spec/hooks-writing.md).
	internal = append(internal, a.hooks.Tools("regel", func() string { return a.houseForRules(snapshot()) })...)
	// Sleep timer: one-time automations in Home Assistant (docs/spec/scheduled-actions.md),
	// tidied away by Mira once they ran (docs/spec/hacs-default.md, 3).
	timers := timer.New(timer.Options{
		Lang: a.lang, HA: a.ha, Own: a.store, Logger: a.log,
		Watch: func(ctx context.Context, entities []string, changed func()) (func(), error) {
			w, err := a.ha.WatchStates(ctx, haws.StateFilter{EntityIDs: entities}, changed)
			if err != nil {
				return nil, err
			}
			return w.Stop, nil
		},
		Players: func(area string) []string { return exposedIn(snapshot(), area, "media_player.") },
		Lights:  func(area string) []string { return exposedIn(snapshot(), area, "light.") },
		Area:    func(name string) string { return snapshot().AreaKeys[name] },
		AreaName: func(id string) string {
			if name := snapshot().AreaNames[id]; name != "" {
				return name
			}
			return id
		},
		Forbidden: func() map[string]any {
			domains, entities := a.hooks.Forbidden(snapshot())
			return map[string]any{"domains": nonEmpty(domains), "entities": nonEmpty(entities)}
		},
	})
	a.timers.Store(timers)
	internal = append(internal, timers.Tools()...)
	a.goRun(ctx, "timers", timers.Run)
	// Mira's alarm at any satellite: an automation in Home Assistant
	// (docs/spec/alarm.md); a once-alarm is deleted after it rang.
	alarms := alarm.New(alarm.Options{
		Lang: a.lang, HA: a.ha, Own: a.store, Logger: a.log,
		Watch: func(ctx context.Context, entities []string, changed func()) (func(), error) {
			w, err := a.ha.WatchStates(ctx, haws.StateFilter{EntityIDs: entities}, changed)
			if err != nil {
				return nil, err
			}
			return w.Stop, nil
		},
		Speaker:  func(sat string) string { return a.speakerOf(ctx, a.entityDevice(sat)) },
		Features: a.supportedFeatures,
		Lights:   func(area string) []string { return exposedIn(snapshot(), area, "light.") },
		Music:    a.alarmMusic,
		SoundURL: func(ctx context.Context, name string) string {
			return strings.TrimRight(a.haAddress(ctx), "/") + satellite.SoundPath + name + ".mp3"
		},
		AreaName: func(id string) string {
			if name := snapshot().AreaNames[id]; name != "" {
				return name
			}
			return id
		},
		Forbidden: func() map[string]any {
			domains, entities := a.hooks.Forbidden(snapshot())
			return map[string]any{"domains": nonEmpty(domains), "entities": nonEmpty(entities)}
		},
		Volume: func() int { return a.liveConfig().Alarm.Volume },
	})
	a.alarms.Store(alarms)
	internal = append(internal, alarms.Tools()...)
	a.goRun(ctx, "alarms", alarms.Run)
	// Radio on the room's speaker (docs/spec/radio.md), only without Music
	// Assistant players, which then play radio as music
	// (docs/spec/music-players.md, part 4).
	internal = append(internal, music.OnlyWithout(radio.Tool(radio.Options{
		Lang: a.lang, Search: radio.Search(a.ha), Play: radio.Play(a.ha),
		// A TECHO5 device shows the station's name and logo when told it
		// before play_media (docs/spec/radio.md).
		Name: func(ctx context.Context, p radio.Player, st radio.Station) error {
			node := a.deviceNode(p.Device)
			if p.Device == "" || node == "" || !a.hasAction(ctx, "esphome", node+"_media_station", "name") {
				return nil
			}
			return a.ha.CallService(ctx, "esphome", node+"_media_station", map[string]any{"name": st.Title}, nil)
		},
		Players: func(area string) []radio.Player {
			snap := snapshot()
			var out []radio.Player
			for id := range snap.ExposedEntities {
				if strings.HasPrefix(id, "media_player.") && snap.EntityArea[id] == area {
					out = append(out, radio.Player{Entity: id, Name: snap.EntityLabel[id], Names: snap.EntityNames[id],
						Device: snap.EntityDevice[id]})
				}
			}
			sort.Slice(out, func(i, j int) bool { return out[i].Entity < out[j].Entity })
			return out
		},
		Area: func(name string) string { return snapshot().AreaKeys[name] },
		AreaName: func(id string) string {
			if name := snapshot().AreaNames[id]; name != "" {
				return name
			}
			return id
		},
	}), func() []music.Player { return musicPlayers(snapshot()) }))
	// Music with Music Assistant: take what plays along to another room
	// (docs/spec/music-players.md, part 2).
	musicOptions := music.Options{
		Lang: a.lang, Logger: a.log,
		Players: func() []music.Player { return musicPlayers(snapshot()) },
		Area:    func(name string) string { return snapshot().AreaKeys[name] },
		Device:  func(id string) (music.Device, bool) { return musicDevice(snapshot(), id) },
		States: func(ctx context.Context, entities []string) (map[string]music.State, error) {
			states, err := a.ha.GetStates(ctx, haws.StateFilter{EntityIDs: entities})
			if err != nil {
				return nil, err
			}
			out := map[string]music.State{}
			for _, s := range states {
				content, _ := s.Attributes["media_content_id"].(string)
				st := music.State{State: s.State, Members: groupMembers(s.Attributes), Content: content}
				placeInSong(a.log, s.EntityID, s.Attributes, &st)
				out[s.EntityID] = st
			}
			return out, nil
		},
		Transfer: func(ctx context.Context, target, source string, autoPlay bool) error {
			data := map[string]any{"source_player": source}
			if autoPlay {
				// A stopped source: without auto_play the target takes
				// the queue and stays idle (music-players.md, row I1).
				data["auto_play"] = true
			}
			return a.ha.CallService(ctx, "music_assistant", "transfer_queue", data, &haws.Target{EntityID: []string{target}})
		},
		// music_play plays by name in one call: Music Assistant finds the
		// item (docs/spec/music-players.md, decision 63).
		Play: func(ctx context.Context, player string, it music.Item) error {
			return a.ha.CallService(ctx, "music_assistant", "play_media", musicItemData(it),
				&haws.Target{EntityID: []string{player}})
		},
		// music_move waits for the target to play (docs/spec/music-players.md,
		// decision 58): one subscription filtered to it.
		Watch: func(ctx context.Context, entity string, fn func(music.State)) (func(), error) {
			return a.ha.WatchEntity(ctx, entity, func(s haws.State) {
				content, _ := s.Attributes["media_content_id"].(string)
				fn(music.State{State: s.State, Content: content})
			})
		},
		Clock: a.clock,
		Join: func(ctx context.Context, leader string, members []string) error {
			return a.ha.CallService(ctx, "media_player", "join", map[string]any{"group_members": members},
				&haws.Target{EntityID: []string{leader}})
		},
		Unjoin: func(ctx context.Context, player string) error {
			return a.ha.CallService(ctx, "media_player", "unjoin", nil, &haws.Target{EntityID: []string{player}})
		},
		// Home Assistant's play_media cannot enqueue; Music Assistant's can
		// (docs/spec/music-players.md, part 5).
		Queue: func(ctx context.Context, player string, it music.Item, enqueue string) error {
			data := musicItemData(it)
			data["enqueue"] = enqueue
			return a.ha.CallService(ctx, "music_assistant", "play_media", data, &haws.Target{EntityID: []string{player}})
		},
		// Neither can it ask for similar music; Music Assistant's radio_mode
		// can (docs/spec/music-players.md, part 6).
		More: func(ctx context.Context, player string, seed music.Item) error {
			data := musicItemData(seed)
			data["enqueue"], data["radio_mode"] = music.EnqueueAdd, true
			return a.ha.CallService(ctx, "music_assistant", "play_media", data, &haws.Target{EntityID: []string{player}})
		},
		// Home Assistant's Assist tools have no seek; its action has
		// (docs/spec/music-players.md, part 8).
		Seek: func(ctx context.Context, player string, position float64) error {
			return a.ha.CallService(ctx, "media_player", "media_seek", map[string]any{"seek_position": position},
				&haws.Target{EntityID: []string{player}})
		},
	}
	if token := a.cfg.MusicAssistant.Token; token != "" {
		// The parts of an item through Music Assistant's own interface
		// (docs/spec/music-players.md, part 12).
		musicOptions.Parts = &massapi.Client{Token: token, Log: a.log.With("component", "massapi")}
	}
	internal = append(internal, music.Tool(musicOptions), music.GroupTool(musicOptions), music.QueueTool(musicOptions),
		music.MoreTool(musicOptions), music.SeekTool(musicOptions), music.PlayTool(musicOptions))
	// Lowering the music in a satellite's area while it listens
	// (docs/spec/music-players.md, part 7).
	var ducker *music.Ducker
	if a.ha != nil {
		ducker = music.NewDucker(a.duckOptions(snapshot))
		a.goRun(ctx, "ducking", ducker.Run)
		// Every volume, the music's found by Mira: the player is the one she
		// lowered (docs/spec/music-players.md, decisions 51 to 55).
		internal = append(internal, music.VolumeTool(a.lang, ducker))
	}
	// Phone calls from the satellite of the turn (docs/spec/phone.md).
	a.phonebook = &phone.Book{On: a.phoneBookOn, Read: a.readPhonebook}
	internal = append(internal, phone.Tool(phone.Options{Lang: a.lang, Book: a.phonebook,
		Line: a.phoneLine, Device: a.intercomDevice, Call: a.callESPHome}))
	// Sounds and cards on the satellite of the turn (docs/spec/satellite.md);
	// no card where the cooking page shows (docs/spec/techo5-cooking.md).
	if a.cookPages == nil {
		a.cookPages = a.newCookPages()
	}
	internal = append(internal, satellite.Tools(satellite.Options{
		Lang: a.lang, Speaker: a.speakerOf, CardAction: a.cardActionOf, BaseURL: a.haAddress,
		OnPage: a.cookPages.Shows,
		Play: func(ctx context.Context, entity, url string, announce bool) error {
			data := map[string]any{"media_content_id": url, "media_content_type": "music"}
			if announce {
				data["announce"] = true
			}
			return a.ha.CallService(ctx, "media_player", "play_media", data, &haws.Target{EntityID: []string{entity}})
		},
		Playing: a.mediaPlaying,
		Show: func(ctx context.Context, action string, c satellite.Card) error {
			domain, service, _ := strings.Cut(action, ".")
			return a.ha.CallService(ctx, domain, service, satellite.CardData(c), nil)
		},
	})...)
	// Pictures drawn by Home Assistant's AI task, shown where the turn is
	// (docs/spec/pictures.md).
	a.pictures = picture.New(picture.Options{
		Lang: a.lang, CardAction: a.cardActionOf, BaseURL: a.haAddress,
		Draw: func(ctx context.Context, description string) (json.RawMessage, error) {
			return a.ha.CallServiceResponseFor(ctx, "ai_task", "generate_image", picture.DrawData(description), picture.DrawBound)
		},
		Show: func(ctx context.Context, action string, c satellite.Card) error {
			domain, service, _ := strings.Cut(action, ".")
			return a.ha.CallService(ctx, domain, service, satellite.CardData(c), nil)
		},
		SendPhoto: func(ctx context.Context, chat, url, caption string) error {
			_, err := a.ha.CallServiceResponse(ctx, "telegram_bot", "send_photo", picture.PhotoData(chat, url, caption))
			return err
		},
		Clear: func(ctx context.Context, days int) error {
			return a.ha.CallService(ctx, "ai_task", "clear_images", map[string]any{"days": days}, nil)
		},
		Start: func(job func(context.Context)) {
			a.goRun(ctx, "picture", func(ctx context.Context) error { job(ctx); return nil })
		},
		Logger: a.log,
	})
	internal = append(internal, a.pictures.Tool())
	if a.ha != nil {
		a.goRun(ctx, "old pictures", a.pictures.Clean)
	}
	// Clips after the answer, titled, on the satellite of the turn
	// (docs/spec/music-quiz.md).
	a.clip = a.newClip()
	internal = append(internal, a.clip.Tools()...)
	// Judging, deciding and drafting are isolated agents (agents.go), bound
	// late: the agent runtime is built after this registry.
	a.watch = watch.New(watch.Options{HA: a.ha, Templates: a.ha, Lang: a.lang, Logger: a.log})
	// What Mira makes in Home Assistant is in its server language
	// (docs/spec/i18n.md, decision 13).
	a.skillHA = skillha.New(skillha.Options{HA: a.ha, Own: a.store, Lang: a.haLang(), Logger: a.log})
	a.removal = removal.New(removal.Options{HA: a.ha, Own: a.store, Scripts: a.skillScripts, Logger: a.log})
	profiler := watch.NewProfiler(watch.ProfilerOptions{Recorder: a.ha, Lang: a.lang, Logger: a.log})
	a.tasks = tasks.New(tasks.Options{
		HouseLang: func(ctx context.Context) i18n.Lang { return a.jobLang(ctx, "") },
		Lang:      a.lang, Store: a.store, Source: a.ha, HA: a.ha, Snapshot: snapshot, Watch: a.watch,
		Profiler:   profiler,
		Model:      a.tasksAssess(),
		Decider:    a.tasksDecide(),
		Planner:    a.tasksPlan(),
		QuietHours: cfg.Notifier.QuietHours, Logger: a.log, HAURL: cfg.HA.URL,
		Forbidden: func() ([]string, []string) { return a.hooks.Forbidden(snapshot()) },
		Hooks:     a.taskEditDecision,
		Persons:   a.persons,
		Places:    a.messagePlaces,
		Satellite: a.satelliteOn,
		Upcoming: func(ctx context.Context, entity string, from, to time.Time) (string, error) {
			// A task's calendar is Mira's own code: read whoever owns it
			// (docs/spec/personal-calendars.md, decision 12).
			return a.calendar.Render(ctx, calendar.Query{From: from, To: to, Calendar: entity, All: true})
		},
	})
	internal = append(internal, a.tasks.Tools()...)
	// A watch offer waits for a device's next run (docs/spec/device-watch.md,
	// step 8): watch_wait with the skill aufgabe, the yes and the no with the
	// offer's.
	a.watchWaiter = watch.NewWaiter(watch.WaiterOptions{HA: a.ha, Profiler: profiler, Offers: watchOffers{a},
		Decline: a.store.DeclineWatch, Watched: a.tasks.Watched, Lang: a.lang, Logger: a.log})
	internal = append(internal, a.watchWaiter.WaitTool(a.tasks.Sensor))
	internal = append(internal, a.watchWaiter.Tools()...)
	checks := map[string]threads.Check{}
	finishers := map[string]threads.Finisher{"memory.save": threads.MemorySave(a.store, a.lang), "message.send": threads.MessageSend()}
	checks["entities"] = a.tasks.CheckEntities
	checks["calendar_writable"] = a.calendar.CheckWritable
	checks["calendar_event"] = a.calendar.CheckEvent
	checks["todo_list"] = a.checkTodoList
	finishers["tasks.automation"] = a.tasks.Finisher()
	checks[tasks.CheckFind] = a.tasks.CheckTask
	finishers[tasks.FinishEdit] = a.tasks.EditFinisher()
	finishers["calendar.delete"] = a.calendar.Delete()
	checks["hook.check"] = func(_ context.Context, v string) (string, error) { return a.hooks.CheckRule(v) }
	finishers["hook.save"] = a.hooks.SaveFinisher(func() *tools.Guard { return a.guard },
		func(p string) string { return a.persons()[p].Name }, nil)
	var known []string
	for name := range finishers {
		known = append(known, name)
	}
	sort.Strings(known)
	a.targetSkills = targets
	agentNames := a.agentNames()
	var startable []skills.Skill
	for _, sk := range targets {
		if fin := sk.Target.Finish; fin.Tool != "" && !strings.HasPrefix(fin.Tool, sk.Name+"__") {
			// A tool finish calls a tool of the target's own skill (docs/spec/threads.md).
			problems = append(problems, skills.NewProblem(sk.Name, skills.KindUnknownFinish, fin.String(),
				"tool "+sk.Name+"__<tool>, "+strings.Join(known, ", ")))
			continue
		}
		if fin := sk.Target.Finish; !sk.Target.Plan && fin.Action == nil && fin.Tool == "" && finishers[fin.Name] == nil {
			problems = append(problems, skills.NewProblem(sk.Name, skills.KindUnknownFinish, fin.Name, strings.Join(known, ", ")))
			continue
		}
		if name := unknownAgent(sk.Target, agentNames); name != "" {
			problems = append(problems, skills.NewProblem(sk.Name, skills.KindUnknownAgent, name))
			continue
		}
		startable = append(startable, sk)
	}
	targets = startable
	a.targetSkills = targets
	a.setProblems(problems)
	a.threads = threads.New(threads.Options{
		Lang: a.lang, Store: a.store, Targets: targets, Checks: checks, Finishers: finishers, Actions: haActions{a},
		RunTool: a.runThreadTool, AskPrivately: a.askThreadPrivately,
		Hooks: a.actionDecision, Persons: a.persons, Logger: a.log, Compose: a.notifyCompose,
		Deliver: func(ctx context.Context, n store.Message, area string) error {
			a.proactiveMu.Lock()
			nf := a.notifier
			a.proactiveMu.Unlock()
			if nf == nil {
				return errors.New("no notifier is running")
			}
			return nf.Tell(ctx, n, area)
		},
		// Bound late: the runtime is built after the threads.
		Run: func(ctx context.Context, id, name string, work func(context.Context) error) error {
			err := a.agents.Job(ctx, agent.Spec{Name: name, Profile: agent.Isolated, Rights: agent.AllRights},
				agent.CallContext{CallID: id, Origin: agent.FromCode, Rights: agent.AllRights}, work)
			if errors.Is(err, agent.ErrCancelled) {
				return threads.ErrWorkCancelled // cancelled with its thread, no failure
			}
			return err
		},
		Cancel:        func(id string) bool { return a.agents.Cancel(id) || a.remote.Cancel(id) },
		Dispatch:      a.dispatchForThread,
		RemoteFailure: a.remote.Failure,
		AgentNames:    a.remote.Names,
		Asking:        a.remote.Asking,
		Answer:        a.remoteAnswer(),
		// A watch offer is started by watch_wait only.
		// So is a deadline thread, by frist_anlegen (docs/spec/deadlines.md).
		// So is an automation's question, by mira.ask
		// (docs/spec/automation-question.md).
		CodeStarted: []string{watch.OfferSkill, deadline.Skill, RoutineSkill, question.Skill},
		// Bound late: the engine is built after the threads
		// (docs/spec/thread-history.md, the summary).
		Record: a.record,
		// How a thread ended goes into getting to know's learning log
		// (docs/spec/getting-to-know.md, decision 31), while it is on.
		Summarized: a.threadLearned,
		// The answering machine's recordings stop with their thread.
		// The cooking page follows the plan (docs/spec/techo5-cooking.md).
		PlanChanged: func(th store.Thread) {
			if a.cookPages != nil {
				a.cookPages.Changed(th)
			}
		},
		Ended: func(ctx context.Context, th store.Thread) {
			// An automation's question tells Home Assistant its answer.
			if a.questions != nil {
				a.questions.Ended(ctx, th)
			}
			if a.cookPages != nil {
				a.cookPages.Ended(th)
			}
			if a.voicemail != nil && th.Target == voicemail.Skill {
				a.voicemail.ThreadEnded(ctx, th.ID)
			}
			// So does a Zigbee pairing it opened, and its device.
			if a.zigbee != nil && th.Target == zigbee.Skill {
				a.waiting.Stop(ctx, th.ID)
				a.zigbee.ThreadEnded(ctx, th.ID)
				a.matter.End(ctx, th.ID)
				a.devices.Release(th.ID)
				a.found.ThreadEnded(th.ID)
			}
			// So do the clips a thread played.
			if a.clip != nil {
				a.clip.StopThread(ctx, th.ID)
			}
			// A watch offer's device is not followed any more.
			if a.watchWaiter != nil && th.Target == watch.OfferSkill {
				a.watchWaiter.Ended(offerOf(th))
			}
			// A deadline's to-do goes as its thread went
			// (docs/spec/deadlines.md, decision 13).
			if a.deadlines != nil {
				a.deadlines.Ended(ctx, th)
			}
		},
		// A done plan stops its clip: the last song of a quiz does not play
		// under the closing words, and the satellite may listen again
		// (docs/spec/music-quiz.md, decision 9).
		Done: func(ctx context.Context, th store.Thread) {
			if a.clip != nil {
				a.clip.StopThread(ctx, th.ID)
			}
		},
	})
	// mira.keep_recipe of Starlark tools (docs/spec/mealie-cooking.md,
	// decision 12): the threads are built after the tools.
	keep := func(ctx context.Context, inv tools.Invocation, skill, title, picture string) {
		a.threads.SetRecipe(ctx, inv, skill, title, picture)
	}
	a.reader.recipe.Store(&keep)
	for _, sk := range targets {
		a.log.Info("target enabled", "target", sk.Name, "finish", sk.Target.Finish)
	}
	internal = append(internal, a.threads.Tools()...)
	registry := tools.NewRegistry(a.mcp, internal...)
	a.reader.reg.Store(registry)
	if ducker != nil {
		// The tool volume replaces Home Assistant's volume tools
		// (docs/spec/music-players.md, decision 55).
		registry.Hide(hiddenVolumeTool)
	}
	// music_play replaces Home Assistant's play_media while there is a Music
	// Assistant player (docs/spec/music-players.md, decision 59).
	registry.Hide(hiddenPlayTool(func() bool { return len(musicPlayers(snapshot())) > 0 }))
	// calendar_events, with the weekday written by the code, replaces Home
	// Assistant's raw calendar__get_events (docs/spec/calendar.md, decision 6).
	registry.Hide(hiddenCalendarTool)
	// "Welche Timer habe ich?" names the sleep timers too
	// (docs/spec/scheduled-actions.md); the empty answer of the countdown
	// timer tools becomes a sentence (docs/spec/intent-results.md, step 2).
	if t := a.timers.Load(); t != nil {
		registry.Supplement(t.Supplement)
		registry.Replace(t.Replace)
	}
	a.tools = registry
	models := map[string]conversation.Chatter{}
	for name, c := range a.models {
		models[name] = c
	}
	guard := tools.NewGuard(a.lang, cfg.Security, a.store, snapshot, a.hooks,
		append(a.addressOptions(), tools.WithRightOf(func(s tools.Spec) string { return agent.RightFor(s).String() }))...)
	a.guard = guard
	a.agents = a.newAgents(registry, guard)
	// How far a spoken answer was heard (docs/spec/streaming.md, step 10).
	heardOf := heard.New(heard.Options{
		Speaker: func(device string) string { return a.speakerOf(context.Background(), device) },
		Watch:   a.watchOne,
		KV:      a.store, NotFound: store.ErrNotFound, Logger: a.log.With("component", "heard"),
	})
	// Getting to know (docs/spec/getting-to-know.md): the learning log takes
	// the turns only while it is on.
	a.learning = &learning.Log{Store: a.store, Log: a.log.With("component", "learning")}
	var learn func(context.Context, conversation.LearnTurn)
	var talk conversation.TalkingPoints
	if cfg.Memory.GettingToKnow {
		learn = a.learning.Note
		a.talk = &learning.Talk{Store: a.store, Judge: a.talkingPointCheck(), Now: clock.Or(a.clock).Now, Loc: time.Local,
			Lang: a.lang, Quiet: quietAt(cfg.Notifier.QuietHours), Log: a.log.With("component", "talking-points")}
		talk = a.talk
	}
	a.usage, a.usageSends = a.newUsage(cfg)
	a.engine = conversation.New(conversation.Options{
		Learn: learn, TalkingPoints: talk,
		Counted: func(ctx context.Context, t conversation.TurnCount) {
			a.usage.Count(ctx, usageSource(t, snapshot()), t.Started, t.Took, t.Failed)
		},
		Spoke: heardOf.Spoke, Interrupted: heardOf.Take, InterruptionWaits: heardOf.Waits, Timers: a.clock,
		Config: cfg, LLM: a.llm, Models: models, Store: a.store, Tools: registry,
		Guard: guard, Agents: a.agents,
		Structure: snapshot, StructurePrompt: a.assist.Text,
		Music: func(l i18n.Lang) string { return music.Section(l, musicPlayers(snapshot())) }, DeviceHints: a.assist.TailFor, DeviceTools: a.mcp.DeviceTools, Telemetry: tel, Logger: a.log,
		Thread: a.threads.Context, JoinThread: a.threads.Join, SummarizeThread: a.threads.Summarize, HoldThread: a.threads.Hold, Identify: a.identify, PersonName: func(p string) string { return a.persons()[p].Name },
		Persona: func() string { return a.liveConfig().Prompt.Persona },
		Character: func(id string) (config.Character, bool) {
			for _, c := range a.liveConfig().Characters {
				if c.ID == id {
					return c, true
				}
			}
			return config.Character{}, false
		},
		ModelFor:    func(agent string) string { return a.liveConfig().ModelFor(agent) },
		HAServer:    haServer,
		CharacterAt: a.places.At,
		// No listening while a clip plays (docs/spec/music-quiz.md).
		Playing:   a.clip.Playing,
		Languages: a.langs,
		Afterword: func(ctx context.Context, area, device, person string) string {
			a.proactiveMu.Lock()
			n := a.notifier
			a.proactiveMu.Unlock()
			if n == nil {
				return ""
			}
			return n.Afterword(ctx, area, device, person)
		},
	})
	a.registerAgents(registry)
	if anyModel(cfg, func(m config.LLM) bool { return m.WarmupOnPrefixChange || m.WarmSlots }) {
		a.warmup = a.engine.RequestWarmup
	}
	// Where each character stands (docs/spec/characters.md, step 4).
	if a.ha != nil {
		a.goRun(ctx, "character places", func(ctx context.Context) error { return a.runCharacterPlaces(ctx, snapshot) })
		a.goRun(ctx, "characters' Telegram bots", a.checkCharacterBots)
	}
	// The side channel of the speech-to-text, if there is one
	// (docs/spec/speculative-turns.md).
	if a.ha != nil && a.cfg.Speculation.EventsURL != "" {
		a.goRun(ctx, "side channel", func(ctx context.Context) error { return a.runSideChannel(ctx, snapshot) })
	}
	return a, nil
}

// startHA connects the WebSocket client and builds the house structure once
// before the first turn. HA being down is not fatal: the service starts with an
// empty layer 4 and fills it when the connection comes up.
func (a *app) startHA(ctx context.Context) error {
	var err error
	a.ha, err = haws.New(haws.Options{
		URL: a.cfg.HA.URL, Token: a.cfg.HA.Token, Logger: a.log,
		// Registry changes may have happened while the connection was down.
		OnConnect: func(ctx context.Context) {
			a.structure.Invalidate()
			if t := a.timers.Load(); t != nil {
				t.Poke()
			}
			if al := a.alarms.Load(); al != nil {
				al.Poke()
			}
			a.started.up(ctx, true, false)
			// Its users may have changed while the connection was down
			// (docs/spec/permissions.md, decision 13).
			if a.haUsers != nil {
				a.haUsers.Reload()
			}
			// Home Assistant's MCP server is down while it restarts: a
			// connection tries it at once, so layer 4 is back without
			// waiting for the next of its growing waits
			// (docs/spec/context.md, 1.2). Until mcp.Start is through, the
			// start does the connecting. Not on this loop: connecting
			// talks to Home Assistant.
			if !a.mcpStarted.Load() {
				return
			}
			go func() {
				ctx := context.WithoutCancel(ctx)
				if a.mcp != nil {
					a.mcp.Wake(ctx, haServer)
				}
				if a.assist != nil {
					a.assist.Trigger(ctx)
				}
			}()
		},
	})
	if err != nil {
		return err
	}
	a.started.fire = func(ctx context.Context) { fireStarted(ctx, a.ha, a.instanceID(), version, a.log) }
	// Home Assistant's users, for the integration's signed calls
	// (docs/spec/permissions.md, decisions 8 and 13).
	a.haUsers = users.New(a.ha, a.log.With("component", "ha-users"))
	a.tokens.SetUsers(a.haUsers)
	// Not on the start's way: subscribing waits for Home Assistant's answer.
	go func() {
		if err := a.haUsers.Start(ctx); err != nil && ctx.Err() == nil {
			a.log.Warn("Home Assistant's user changes are not followed; signed calls for a user read the users when needed",
				"error", err)
		}
	}()
	a.structure = structure.NewCache(structure.Options{
		Source: a.ha, Subscriber: a.ha, Exposed: a.exposed,
		Debounce: a.cfg.HA.StructureDebounce.Duration(), Logger: a.log,
		OnChange: func(s structure.Snapshot) {
			// An asking device that came or went changes the tools it is
			// offered.
			if !slices.Equal(a.askingDevices, s.AskingDevices) {
				a.askingDevices = s.AskingDevices
				if a.mcp != nil {
					go a.mcp.Refresh(context.WithoutCancel(ctx))
				}
			}
			// The Assist prompt follows the registry; its own change
			// triggers the warmup.
			a.assist.Trigger(ctx)
			// A satellite that came or went has a select of its own
			// (docs/spec/characters.md, step 4).
			a.places.signal()
		},
	})
	// ha.entities and ha.state of the skills' Starlark tools (docs/spec/api-tools.md, decision 24).
	a.reader.setHA(a.structure.Snapshot, a.ha.State)

	authFailed := make(chan error, 1)
	a.background.Add(1)
	go func() {
		defer a.background.Done()
		if err := a.ha.Run(ctx); err != nil && ctx.Err() == nil {
			a.log.Error("home assistant connection stopped", "error", err)
			authFailed <- err
		}
	}()

	// real time: a bound of a call or of the service's start or stop; no test waits for it
	waitCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	ready := make(chan error, 1)
	var waitErr error
	go func() { ready <- a.ha.WaitReady(waitCtx) }()
	select {
	case err := <-authFailed:
		return fmt.Errorf("home assistant: %w", err)
	case waitErr = <-ready:
	}
	if a.ha.Connected() {
		if _, err := a.structure.Rebuild(ctx); err != nil {
			a.log.Error("initial structure build failed", "error", err)
		}
	} else {
		a.log.Warn("home assistant not reachable yet; starting without the house structure", "error", waitErr)
	}
	a.goRun(ctx, "ha-structure", a.structure.Run)
	return nil
}

// closeLogged closes c at an end and leaves a log line when that fails:
// nothing else can be done then, but it is not quiet.
func closeLogged(log *slog.Logger, what string, c interface{ Close() error }) {
	if err := c.Close(); err != nil {
		log.Warn("could not close "+what, "error", err)
	}
}

func (a *app) goRun(ctx context.Context, name string, fn func(context.Context) error) {
	a.background.Add(1)
	go func() {
		defer a.background.Done()
		if err := fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			a.log.Error("background task stopped", "task", name, "error", err)
		}
	}()
}

// close waits for the background loops (ctx must be cancelled first) and
// flushes telemetry.
// modelClient is the client of one model entry; a model signed in with a
// subscription gets its token through the sign-in.
func (a *app) modelClient(name string, m config.LLM, tel *telemetry.Provider) *llm.Client {
	o := llm.Options{BaseURL: m.BaseURL, APIKey: m.APIKey, Model: m.Model,
		Timeout: m.Timeout.Duration(), MaxRetries: 2, Telemetry: tel, Log: a.log}
	if a.modelUsage != nil {
		o.Used = func(ctx context.Context, u llm.CallUsage) { a.modelUsage.Count(ctx, name, u) }
	}
	if m.APIKey == config.TokenSubscription {
		o.APIKey = ""
		o.HTTPClient = &http.Client{Timeout: m.Timeout.Duration(), Transport: a.signin.Transport(name, nil)}
	}
	return llm.New(o)
}

// subscribedModels are the models with token subscription, sorted.
func (a *app) subscribedModels() []string {
	if a.signin == nil {
		return nil
	}
	var out []string
	for name, m := range a.cfg.Models {
		if m.APIKey == config.TokenSubscription {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func (a *app) close() {
	if a.signin != nil {
		a.signin.Close() // the sign-ins that wait for the user
	}
	if a.agents != nil {
		// The asynchronous runs stop between rounds and go on after the
		// next start.
		// real time: a bound of a call or of the service's start or stop; no test waits for it
		stopCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		a.agents.Close(stopCtx)
		stop()
	}
	if a.mcp != nil {
		a.mcp.Close()
	}
	if a.talk != nil {
		a.talk.Wait() // the checks of talking points on their way
	}
	a.background.Wait()
	a.proactiveWG.Wait()
	if a.notifyShared != nil {
		a.notifyShared.Wait()
	}
	// Turns still running store their answer before the store closes; the
	// limit is the stop's safety net only (docs/spec/endings.md, EN-06).
	if a.engine != nil {
		// real time: a bound of a call or of the service's start or stop; no test waits for it
		turnsCtx, stopTurns := context.WithTimeout(context.Background(), 10*time.Second)
		if err := a.engine.WaitTurns(turnsCtx); err != nil {
			a.log.Warn("turns still running at the stop; the store closes under them", "after", "10s")
		}
		stopTurns()
	}
	if a.store != nil {
		closeLogged(a.log, "the store", a.store)
	}
	// real time: a bound of a call or of the service's start or stop; no test waits for it
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = a.tel.Shutdown(shutdownCtx)
}

func runAgent(parent context.Context, cfg config.Config, p prepared) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	a, err := build(ctx, cfg, buildOptions{pairing: p.pairing, configPath: p.path, haFromSetup: p.haFromSetup, logTo: p.logTo,
		mainMoveErr: p.mainMoveErr})
	if err != nil {
		return err
	}
	defer a.close()
	defer cancel() // runs before close: stop the loops, then wait for them
	logPairing(a.log, p)

	if err := a.llm.Health(ctx); err != nil {
		a.log.Warn("llm server is not answering yet", "error", err)
	}
	a.goRun(ctx, "warmup", a.engine.RunWarmups)
	a.startUsage(ctx, a.usageSends)
	// A warmed local model that comes back is warmed again
	// (docs/spec/models.md, When a local model comes back).
	if watched := modelwatch.Watched(cfg); len(watched) > 0 {
		mw := modelwatch.New(modelwatch.Options{Models: watched, Clock: a.clock, Logger: a.log.With("component", "modelwatch"),
			Warm: a.engine.Rewarm})
		a.engine.OnUnreachable(mw.Down)
		a.goRun(ctx, "modelwatch", mw.Run)
	}
	// Mira's blueprints, once Home Assistant is connected (step A2 of
	// docs/spec/device-watch.md); a failure is logged there and tried again
	// at first use.
	a.goRun(ctx, "watch-blueprints", func(ctx context.Context) error {
		if err := a.ha.WaitReady(ctx); err != nil {
			return err // the service stops: goRun takes it as the end
		}
		_ = a.watch.Ready(ctx)
		return nil
	})
	// The skills' blueprints and automations, once Home Assistant is
	// connected (docs/spec/skill-files.md, steps 5 and 6); every failure is
	// logged there and kept for the repairs.
	a.goRun(ctx, "skill-blueprints", func(ctx context.Context) error {
		if err := a.ha.WaitReady(ctx); err != nil {
			return err // the service stops: goRun takes it as the end
		}
		a.skillHA.Run(ctx, a.skillsOn)
		// Each script a skill declares is a tool of that skill, made once
		// Home Assistant has the script (docs/spec/skill-files.md,
		// decision 27).
		if scripts := a.skillHA.Tools(ctx, a.skillsOn); len(scripts) > 0 {
			a.tools.Add(scripts...)
			names := make([]string, len(scripts))
			for i, t := range scripts {
				names[i] = t.Name
			}
			a.log.Info("skill scripts are tools of their skills", "tools", names)
		}
		return nil
	})
	// Urgent messages nobody acknowledged get an event for automations and
	// are phoned through Mira FRITZ!Box's line (docs/spec/urgent-calls.md).
	a.urgentCalls = a.newUrgentCalls()
	a.goRun(ctx, "urgent-calls", a.urgentCalls.Run)
	// The watch offers that wait for a device's next run are followed again
	// (docs/spec/device-watch.md, step 8).
	a.goRun(ctx, "watch-offers", func(ctx context.Context) error {
		if a.threads == nil || !a.threads.HasTarget(watch.OfferSkill) {
			return nil
		}
		if err := a.ha.WaitReady(ctx); err != nil {
			return err // the service stops: goRun takes it as the end
		}
		a.watchWaiter.Resume(ctx)
		return a.watchWaiter.Run(ctx)
	})
	// A rule written, changed or deleted in hooks/ applies without a restart
	// (docs/spec/hooks-writing.md, Reloading).
	a.goRun(ctx, "hooks", func(ctx context.Context) error { a.hooks.Watch(ctx, 2*time.Second); return nil })
	// The phone book once soon after the start, so Mira's page shows whether
	// the access works before the first call (docs/spec/phone.md).
	// Whether Mira FRITZ!Box is there for the answering machine, for the
	// skill's problem.
	if a.voicemailOn() {
		a.goRun(ctx, "voicemail", func(ctx context.Context) error {
			if err := a.voicemail.Probe(ctx); err != nil {
				a.log.Warn("answering machine not read", "error", err)
			}
			return nil
		})
	}
	if a.phonebook.IsOn() {
		a.goRun(ctx, "phonebook", func(ctx context.Context) error {
			// Once Home Assistant's connection is up: the phone book is read
			// through it.
			if err := a.ha.WaitReady(ctx); err != nil {
				return err // the service stops: goRun takes it as the end
			}
			if _, err := a.phonebook.Contacts(ctx); err != nil {
				a.log.Warn("phone book not read", "error", err)
			} else {
				a.log.Info("phone book read", "books", a.phonebook.Status().Books)
			}
			return nil
		})
	}
	if warmsAtStart(cfg) {
		a.engine.RequestWarmup(conversation.WarmupStartup)
	}
	a.goRun(ctx, "session-purge", func(ctx context.Context) error {
		t := clock.Or(a.clock).NewTicker(10 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-t.C():
				// A history a turn runs in stays until after the turn.
				if n, err := a.store.PurgeExpiredSessions(ctx, a.engine.SessionsInUse()...); err != nil {
					a.log.Warn("session purge failed", "error", err)
				} else if n > 0 {
					a.log.Info("expired sessions purged", "count", n)
				}
				if pr, err := a.store.PruneFinished(ctx); err != nil {
					a.log.Warn("pruning finished rows failed", "error", err)
				} else {
					if pr != (store.Pruned{}) {
						a.log.Info("finished rows pruned", "messages", pr.Messages, "assessments", pr.Assessments,
							"announcements", pr.Announcements, "threads", pr.Threads, "partner_calls", pr.AccessCalls)
					}
					if pr.LearningLog > 0 {
						a.log.Warn("learning log rows deleted unlearned after 24 hours; the learning runs failed meanwhile",
							"rows", pr.LearningLog)
					}
				}
			}
		}
	})

	if a.threads != nil && a.threads.HasTargets() {
		a.goRun(ctx, "threads", a.threads.Run)
	}

	if a.mail != nil {
		a.goRun(ctx, "mail", a.mail.Run)
	}
	if a.inbox != nil {
		a.goRun(ctx, "inbox", a.inbox.Run)
		a.goRun(ctx, "inbox-catch-up", a.inboxCatchUp)
	}

	// One scheduler for the skills' schedules and Mira's own: one job after
	// the other (docs/spec/schedules.md).
	// A job that starts while Home Assistant's prompt is missing waits for
	// it instead of failing (docs/spec/context.md, 1.2).
	a.runner = &skills.Runner{Set: a.skills, Tasker: a.engine, Store: a.store, Logger: a.log, People: a.briefingPeople, PersonNamed: a.personNamed,
		Ready: a.assist.Ready, AfterJob: a.afterJob, LangOf: a.jobLang}
	if cfg.Memory.ProfileSchedule != "" {
		compactor := a.profileCompactor()
		job, err := skills.NewSystemJob(profileJob, "Profile aus den Erinnerungen neu bauen", cfg.Memory.ProfileSchedule,
			func(ctx context.Context) (string, error) {
				n, err := compactor.Rebuild(ctx)
				return fmt.Sprintf("%d Profile neu gebaut", n), err
			})
		if err != nil {
			return err
		}
		a.runner.System = append(a.runner.System, job)
	}
	// Getting to know: every full hour, the learning (docs/spec/getting-to-know.md,
	// decision 12).
	if cfg.Memory.GettingToKnow {
		learner := a.learner()
		job, err := skills.NewSystemJob(learnJob, "Aus den Gesprächen lernen (Kennenlernen)", "0 * * * *", learner.Hour)
		if err != nil {
			return err
		}
		a.runner.System = append(a.runner.System, job)
	}
	a.goRun(ctx, "schedules", a.runner.Run)
	// Getting to know switched off: its learning log goes, at every start, so
	// a deletion that failed is tried again (docs/spec/getting-to-know.md,
	// decision 24).
	if !cfg.Memory.GettingToKnow {
		if err := a.learning.SwitchedOff(ctx); err != nil {
			a.log.Error("getting to know is off, but its learning log or talking points could not be deleted; tried again at the next start",
				"error", err)
		}
	}

	// The persons come from Home Assistant; read them before the notifier
	// starts with them.
	if a.ha.Connected() {
		if _, err := a.people.refresh(ctx, a.ha); err != nil {
			a.log.Warn("could not read the persons", "error", err)
		} else {
			a.logPeople()
		}
	}
	a.runCtx = ctx
	// Right after switching on, each known person gets a first curiosity
	// question (docs/spec/getting-to-know.md, decision 13).
	if cfg.Memory.GettingToKnow && !cfg.Server.Eval {
		a.goRun(ctx, "getting-to-know-first", a.firstLearningRuns)
	}
	a.goRun(ctx, "people", a.watchPeople)
	a.goRun(ctx, "services", a.watchServices)
	// The eval runner's service announces nothing: the test Mira next to it
	// does that, and an eval must not speak on a real device.
	if !cfg.Server.Eval {
		a.restartMu.Lock()
		a.startProactive(ctx)
		a.proactiveOn = true
		a.restartMu.Unlock()
	} else if a.voicemailOn() {
		// It watches the answering machine without the notifier: a recording
		// becomes a message as in the house (docs/spec/voicemail.md,
		// decision 12).
		a.goRun(ctx, "voicemail-watch", func(ctx context.Context) error { a.watchPhone(ctx, nil); return nil })
	}
	// Asynchronous runs that were running when the service stopped go on;
	// threads that were working start their work anew.
	if err := a.agents.Resume(ctx); err != nil {
		a.log.Error("could not take up the asynchronous runs", "error", err)
	}
	// So do the calls of remote agents, once their cards are read
	// (docs/spec/remote-agents.md, G).
	a.remote.Resume(ctx)
	if a.threads != nil && a.threads.HasTargets() {
		a.threads.Resume(ctx)
	}

	errs := make(chan error, 2)

	if cfg.Server.Announce {
		a.announce(ctx)
	}

	httpServer := &http.Server{
		Addr:              cfg.Server.Listen,
		Handler:           a.httpHandler(ctx),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       serverRead,
		WriteTimeout:      serverWrite,
		IdleTimeout:       serverIdle,
	}
	if cfg.Server.Token == "" {
		a.log.Warn("server.token is empty: the HTTP API accepts unauthenticated requests")
	}
	if ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", cfg.Server.Listen); err != nil {
		errs <- fmt.Errorf("http: %w", err)
	} else {
		go func() {
			if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errs <- fmt.Errorf("http: %w", err)
			}
		}()
		// The address listened on: with port 0 the one the system chose
		// (the tests take a port this way, never one freed before).
		a.log.Info("http api listening", "addr", ln.Addr().String())
		a.started.up(ctx, false, true)
		// Up only once it listens: a failed listen ends run below, and
		// nobody waits on a service that is gone.
		a.log.Info("mira is up", "version", version)
	}

	var runErr error
	select {
	case <-ctx.Done():
		a.log.Info("shutting down")
	case <-a.restartAsked:
		a.log.Info("restarting: the calls on their way finish first")
		runErr = errRestart
	case runErr = <-errs:
		if errors.Is(runErr, context.Canceled) {
			runErr = nil
		}
	}
	// The HTTP server first, while the loops still run: a call on its way
	// (a turn, an owner's click that waits for a companion) finishes with
	// what it needs; after the bound, and for clients that hold a
	// connection without sending anything, close hard. Then the loops.
	// real time: a bound of a call or of the service's start or stop; no test waits for it
	shutdownCtx, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		a.log.Warn("calls still on their way at the stop; their connections are closed", "after", "3s", "error", err)
		_ = httpServer.Close()
	}
	cancel()
	return runErr
}

// errRestart ends run when a restart was asked for: main starts the service
// anew once everything is closed (decision 62).
var errRestart = errors.New("a restart was asked for")

// restart asks run to stop as at a stop and to start anew then; the calls
// on their way finish first (docs/spec/companions.md, decision 62). Asked
// twice, it is one restart.
func (a *app) restart() {
	a.restartOnce.Do(func() { close(a.restartAsked) })
}

// instanceID is the service's stable id, or "" if the store cannot give one.
func (a *app) instanceID() string {
	id, err := a.store.InstanceID(context.Background())
	if err != nil {
		a.log.Warn("no instance id", "error", err)
	}
	return id
}

// announce makes the service discoverable by Home Assistant. A failure only
// costs discovery; the integration can still be set up by address.
func (a *app) announce(ctx context.Context) {
	if announce.Loopback(a.cfg.Server.Listen) {
		a.log.Info("not announcing: server.listen is loopback only", "listen", a.cfg.Server.Listen)
		return
	}
	id, err := a.store.InstanceID(ctx)
	if err != nil {
		a.log.Warn("no instance id, not announcing", "error", err)
		return
	}
	opts := announce.Options{Instance: a.cfg.Server.Name, ID: id, Version: version, Listen: a.cfg.Server.Listen, Logger: a.log}
	go func() {
		err := announce.Run(ctx, opts)
		if err != nil && ctx.Err() == nil {
			a.log.Warn("mdns announcement failed", "error", err)
		}
	}()
	toSupervisor(ctx, a.log, opts)
}

// toSupervisor announces the service to the Supervisor when it runs as an
// app (docs/spec/app.md, Found by Home Assistant), beside the start. A
// failure only costs "Discovered"; the warning says how to add Mira instead.
func toSupervisor(ctx context.Context, log *slog.Logger, opts announce.Options) {
	sv := announce.SupervisorFromEnv(true)
	if sv == nil {
		return
	}
	sv.Logger = log
	go func() {
		if err := sv.Announce(ctx, opts); err != nil && ctx.Err() == nil {
			log.Warn("not announced to the Supervisor: Mira is not under Discovered in Home Assistant; "+
				"add her there with the address http://localhost:8787", "component", "announce", "error", err)
		}
	}()
}

// startProactive runs the notifier, which delivers messages, with the live
// config. It gets its own context so the web UI can restart it with a
// changed config. What raises messages are tasks: Home Assistant
// automations calling Mira's actions.
func (a *app) startProactive(parent context.Context) {
	a.proactiveMu.Lock()
	defer a.proactiveMu.Unlock()
	cfg := a.liveConfig()
	cfg.Persons = a.persons()
	ctx, cancel := context.WithCancel(parent)
	a.proactiveCancel = cancel
	if a.notifyShared == nil {
		a.notifyShared = notifier.NewShared(parent)
	}

	n := notifier.New(notifier.Options{
		Shared: a.notifyShared, Config: cfg, Store: a.store, HA: a.ha, Logger: a.log, Telemetry: a.tel, Structure: a.structure.Snapshot,
		Composer: a.notifyCompose, Character: a.characterOfSatellite, Instruction: a.kindInstruction, Screens: a.screens(ctx, cfg), Languages: a.langs,
		Phone: a.phoneNews(), Record: a.record, Asks: a.threadAsks, Labels: a.threadLabels,
		Urgent: func(m store.Message) {
			if a.urgentCalls != nil {
				a.urgentCalls.Urgent(parent, urgentMessage(m))
			}
		},
	})
	a.notifier = n
	a.startChoices(ctx)
	a.startCookPage(ctx)
	if a.voicemailOn() {
		a.goProactive(ctx, "voicemail-watch", func(ctx context.Context) error { a.watchPhone(ctx, n); return nil })
	}
	// A new message shows on the room's indicator at once, not at the
	// next minute.
	a.store.OnMessage(func() {
		// real time: a bound of a call or of the service's start or stop; no test waits for it
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		n.SyncIndicators(ctx)
	})
	a.goProactive(ctx, "notifier", func(ctx context.Context) error { return n.Run(ctx, a.ha) })
}

// record writes a record into an own history as one turn: a thread's
// summary (docs/spec/thread-history.md) and a delivery into a Telegram chat
// (docs/spec/telegram-history.md). Bound late: the engine is built after
// the threads.
func (a *app) record(ctx context.Context, key, record, ack string, foreign bool) error {
	if a.engine == nil {
		return errors.New("no conversation engine yet")
	}
	return a.engine.Record(ctx, key, record, ack, foreign)
}

// haUser is the service's Home Assistant user id, asked once: the integration
// lets only this user manage Mira's automations.
func (a *app) haUser(ctx context.Context) string {
	a.haUserMu.Lock()
	defer a.haUserMu.Unlock()
	if a.haUserID == "" {
		id, err := a.ha.CurrentUser(ctx)
		if err != nil {
			a.log.Warn("could not read the service's Home Assistant user", "error", err)
			return ""
		}
		a.haUserID = id
	}
	return a.haUserID
}

// boundSkills are the skills Mira binds tools to: such a skill can be
// opened even when it has a target, as its tools come with skill_open
// (docs/spec/threads.md; docs/spec/cooking.md, decision 5). Its own Go tools
// count, and the tools of its tools.star, which are made only after the
// skills are sorted (docs/spec/mealie-cooking.md, ML-18).
func boundSkills(internal []tools.InternalTool, all []skills.Skill) map[string]bool {
	bound := map[string]bool{}
	for _, t := range internal {
		if t.Skill != "" {
			bound[t.Skill] = true
		}
		for _, sk := range t.Skills {
			bound[sk] = true
		}
	}
	for _, sk := range all {
		if sk.Starlark != nil && len(sk.Starlark.Tools) > 0 {
			bound[sk.Name] = true
		}
	}
	return bound
}

// builtinTargets are the goal skills that are always on.
func builtinTargets() []string {
	return []string{"aufgabe", "aufgabe-aendern", "merken", "wecker", "termin", "termin-absagen", "todo", "kochen", "regel",
		"ueberwachung-anbieten", RoutineSkill, question.Skill}
}

// builtinSkills are Mira's own skills beside the goals and the mail that
// are always on: nachdenken, where the conversation hands a question to the
// strongest model (docs/spec/agents.md, Decided 44); postfach, the inbox's
// reading (docs/spec/inbox.md, decision 30).
func builtinSkills() []string { return []string{"nachdenken", "postfach"} }

// readMessages answers "Hast du eine Benachrichtigung?": by voice what waits
// for the satellite's room, on Telegram what waits for that person.
// messageNotifier is the notifier for the message tools; not running (the
// chat command) it is made here: reading needs no loop.
func (a *app) messageNotifier() *notifier.Notifier {
	a.proactiveMu.Lock()
	defer a.proactiveMu.Unlock()
	if a.notifier == nil {
		a.notifier = notifier.New(notifier.Options{Config: a.cfg, Store: a.store, HA: a.ha, Logger: a.log, Telemetry: a.tel,
			Structure: a.structure.Snapshot, Composer: a.notifyCompose, Character: a.characterOfSatellite, Instruction: a.kindInstruction, Languages: a.langs,
			Record: a.record, Asks: a.threadAsks, Labels: a.threadLabels})
	}
	return a.notifier
}

// asker is where the message tools' asker is: a voice turn's room and
// satellite, and the person whose messages they may read elsewhere.
func (a *app) asker(ctx context.Context, inv tools.Invocation) (area, device string, receiver store.Receiver, err error) {
	device = inv.DeviceID
	if inv.Channel == config.ChannelVoice {
		sess, err := a.store.GetSession(ctx, inv.SessionKey)
		if err != nil && !errors.Is(err, store.ErrNotFound) {
			return "", "", "", err
		}
		area = sess.AreaID
		if device == "" {
			device = sess.DeviceID
		}
	}
	return area, device, tools.ReceiverFor("", inv, a.persons()), nil
}

// openMessages serves messages_list and message_ack (docs/spec/messages.md,
// Who sees which open messages; Sender and receiver): what the asker may
// hear, what they sent to others, and in an urgent call's turn that call's
// message (step 4).
func (a *app) openMessages(ctx context.Context, inv tools.Invocation) (tools.Listing, error) {
	n := a.messageNotifier()
	area, _, receiver, err := a.asker(ctx, inv)
	if err != nil {
		return tools.Listing{}, err
	}
	list, others, err := n.Open(ctx, area, receiver)
	if err != nil {
		return tools.Listing{}, err
	}
	if id := a.callMessage(inv); id != "" && !slices.ContainsFunc(list, func(m store.Message) bool { return m.ID == id }) {
		m, err := a.store.GetMessage(ctx, id)
		switch {
		case err == nil && (m.State == store.MessagePending || m.State == store.MessageDelivered):
			list = append(list, m)
		case err != nil && !errors.Is(err, store.ErrNotFound):
			return tools.Listing{}, err
		}
	}
	sent, err := n.Sent(ctx, inv.Person, false)
	if err != nil {
		return tools.Listing{}, err
	}
	return tools.Listing{Messages: list, Others: others, Sent: a.sentTo(sent)}, nil
}

// reminderChoice serves reminder_list and reminder_cancel
// (docs/spec/messages.md, Sender and receiver, step 3).
func (a *app) reminderChoice(ctx context.Context, inv tools.Invocation) (tools.Listing, error) {
	n := a.messageNotifier()
	area, _, receiver, err := a.asker(ctx, inv)
	if err != nil {
		return tools.Listing{}, err
	}
	list, others, err := n.Reminders(ctx, area, receiver)
	if err != nil {
		return tools.Listing{}, err
	}
	sent, err := n.Sent(ctx, inv.Person, true)
	if err != nil {
		return tools.Listing{}, err
	}
	return tools.Listing{Messages: list, Others: others, Sent: a.sentTo(sent)}, nil
}

// sentTo names the receiver of each of one's own messages as the model
// reads it: a person by name, a room by its name, else the receiver.
func (a *app) sentTo(list []store.Message) []tools.Sent {
	persons := a.persons()
	names := a.structure.Snapshot().AreaNames
	out := make([]tools.Sent, 0, len(list))
	for _, m := range list {
		to := m.Receiver.String()
		if p, ok := persons[m.Receiver.Person()]; ok && p.Name != "" {
			to = p.Name
		} else if name := names[m.AreaID]; m.Receiver.IsPlace() && name != "" {
			to = name
		}
		out = append(out, tools.Sent{Message: m, To: to})
	}
	return out
}

// callMessage is the message of the urgent call whose conversation the
// turn is, "" otherwise.
func (a *app) callMessage(inv tools.Invocation) string {
	if a.urgentCalls == nil {
		return ""
	}
	return a.urgentCalls.Message(callConversation(inv.SessionKey))
}

// callConversation is the conversation id of a voice turn's session key
// (conversation.SessionKey), "" for a turn of another channel: a call
// comes through Home Assistant's voice pipeline.
func callConversation(sessionKey string) string {
	id, ok := strings.CutPrefix(sessionKey, string(config.ChannelVoice)+":")
	if !ok {
		return ""
	}
	return id
}

func (a *app) readMessages(ctx context.Context, inv tools.Invocation) (tools.Reading, error) {
	n := a.messageNotifier()
	area, device, receiver, err := a.asker(ctx, inv)
	if err != nil {
		return tools.Reading{}, err
	}
	got, err := n.ReadOut(ctx, area, device, receiver)
	if err != nil {
		return tools.Reading{}, err
	}
	r := tools.Reading{Text: got.Text, Others: got.Others}
	for _, ld := range got.Leads {
		r.Leads = append(r.Leads, tools.Lead{Line: ld.Line, Skill: ld.Skill, Thread: ld.Thread, Instruction: ld.Instruction})
	}
	if a.voicemail == nil || !a.voicemailOn() {
		return r, nil
	}
	// After Mira's own messages, the missed calls: the recordings are a
	// message of their own (docs/spec/messages.md, decision 19).
	if line := a.voicemail.NewsLine(ctx); line != "" {
		r.Text = strings.TrimSpace(r.Text + "\n" + line)
	}
	return r, nil
}

func (a *app) goProactive(ctx context.Context, name string, fn func(context.Context) error) {
	a.proactiveWG.Add(1)
	go func() {
		defer a.proactiveWG.Done()
		if err := fn(ctx); err != nil && !errors.Is(err, context.Canceled) {
			a.log.Error("background task stopped", "task", name, "error", err)
		}
	}()
}

// restartProactive ends the notifier's loop and starts a new one with the
// live config at once. Nothing that runs is interrupted: the old loop ends
// after its current step, its deliveries run to their end on the service's
// life, and the new loop begins after the old one (docs/spec/messages.md, A
// change of the configuration while a delivery runs); the caller waits for
// none of it. The whole of it runs under restartMu: two restarts at once
// (the page's settings and a change of the persons) would otherwise both
// cancel the old notifier and start two. Before the first start (or in an
// eval) it does nothing: the first start reads the live config itself.
func (a *app) restartProactive(parent context.Context) {
	a.restartMu.Lock()
	defer a.restartMu.Unlock()
	if !a.proactiveOn {
		return
	}
	a.proactiveMu.Lock()
	cancel := a.proactiveCancel
	a.proactiveMu.Unlock()
	if cancel != nil {
		cancel()
	}
	a.startProactive(parent)
	a.log.Info("notifier restarted with the changed config")
}

// roomAreas are the rooms now: the areas with a satellite, sorted
// (docs/spec/room-quiet.md).
func (a *app) roomAreas() []string {
	sats := a.liveConfig().Satellites
	if sats == nil {
		sats = a.cfg.Satellites // the chat command has no live config
	}
	out := make([]string, 0, len(sats))
	for area, list := range sats {
		if len(list) > 0 {
			out = append(out, area)
		}
	}
	sort.Strings(out)
	return out
}

func (a *app) liveConfig() config.Config {
	a.liveMu.Lock()
	defer a.liveMu.Unlock()
	return a.live
}

// haKeys are the notifier's parts that come from Home Assistant while it
// manages the rooms.
var haKeys = []string{"morning_trigger", "room_mode", "indicators"}

// setSections applies sections (YAML by name) to the running config,
// validates the whole and restarts what depends on them. write, when not
// nil, stores them first (the page's go into mira.yaml); what Home
// Assistant sends is held in memory only.
func (a *app) setSections(runCtx context.Context, sections map[string][]byte, write func() error) error {
	a.liveMu.Lock()
	next := a.live
	for name, raw := range sections {
		if err := next.ApplySection(name, raw); err != nil {
			a.liveMu.Unlock()
			return err
		}
	}
	if err := next.Validate(); err != nil {
		a.liveMu.Unlock()
		return err
	}
	if write != nil {
		if err := write(); err != nil {
			a.liveMu.Unlock()
			return err
		}
	}
	a.live = next
	a.liveMu.Unlock()
	a.restartProactive(runCtx)
	if _, ok := sections["characters"]; ok && a.ha != nil {
		a.goRun(runCtx, "characters' Telegram bots", a.checkCharacterBots)
	}
	// A person added or renamed may have no number for an urgent call
	// (docs/spec/urgent-calls.md, The repair).
	if _, ok := sections["persons"]; ok && a.urgentCalls != nil {
		a.goRun(runCtx, "urgent-call numbers", func(ctx context.Context) error { a.urgentCalls.LookAtNumbers(ctx); return nil })
	}
	// The alarm volume goes into the alarms already set (docs/spec/alarm.md,
	// decision 21), by the alarms' loop, after the page has its answer.
	if _, ok := sections["alarm"]; ok {
		if al := a.alarms.Load(); al != nil {
			al.VolumeChanged()
		}
	}
	return nil
}

// uiConfig adapts the app to the web UI.
type uiConfig struct {
	a      *app
	runCtx context.Context
}

func (u uiConfig) Section(name string) (json.RawMessage, error) {
	return u.a.liveConfig().SectionJSON(name)
}

// SetSections writes the page's sections into mira.yaml and applies them.
// While Home Assistant manages the rooms, the file keeps its own notifier
// parts for them and Mira runs with Home Assistant's.
func (u uiConfig) SetSections(ctx context.Context, sections map[string]json.RawMessage) error {
	if u.a.editor() == nil {
		return errors.New("Mira hat keine mira.yaml, in die sie schreiben kann.")
	}
	// Mira runs with the whole section; the file gets what differs from
	// the defaults.
	yamls := make(map[string][]byte, len(sections))
	inFile := make(map[string][]byte, len(sections))
	for name, raw := range sections {
		if err := literalJSON(u.a.lang, name, raw); err != nil {
			return err
		}
		y, err := config.SectionYAML(name, raw)
		if err != nil {
			return err
		}
		yamls[name] = y
		set, err := config.WithoutDefaults(name, raw)
		if err == nil {
			inFile[name], err = config.SectionYAML(name, set)
		}
		if err != nil {
			return err
		}
	}
	keep := []string(nil)
	if u.HAManaged() {
		keep = haKeys
	}
	return u.a.setSections(u.runCtx, yamls, func() error { return u.a.edit.writeSections(inFile, keep) })
}

// SetHASections applies what Home Assistant sends; it is held in memory
// only and sent again after a restart (the empty fingerprint).
func (u uiConfig) SetHASections(ctx context.Context, sections map[string]json.RawMessage) error {
	yamls := make(map[string][]byte, len(sections))
	for name, raw := range sections {
		y, err := config.SectionYAML(name, raw)
		if err != nil {
			return err
		}
		yamls[name] = y
	}
	if err := u.a.setSections(u.runCtx, yamls, nil); err != nil {
		return err
	}
	u.a.liveMu.Lock()
	u.a.haSent, u.a.haManaged = true, true
	u.a.liveMu.Unlock()
	return nil
}

func (u uiConfig) HAManaged() bool {
	u.a.liveMu.Lock()
	defer u.a.liveMu.Unlock()
	return u.a.haManaged
}

// ReleaseHA hands the sections back to the page; Home Assistant's values
// hold until Mira restarts.
func (u uiConfig) ReleaseHA() {
	u.a.liveMu.Lock()
	u.a.haManaged = false
	u.a.liveMu.Unlock()
}

// httpHandler serves the web UI and its API under /ui and /v1/ui/, and the
// HA integration's API everywhere else.
func (a *app) httpHandler(runCtx context.Context) http.Handler {
	cfg := a.cfg
	opts := haconv.Options{
		Characters:   func() []config.Character { return a.liveConfig().Characters },
		AITaskModels: func() []haconv.StatusModel { return aiTaskModels(a.liveConfig()) },
		Generate:     a.generate,
		Evaluate: func(ctx context.Context, name string, req decide.Request) (decide.Result, error) {
			return a.agents.DecideOn(ctx, name, req, agent.CallContext{Origin: agent.FromAutomation})
		},
		Eval: cfg.Server.Eval, EvalRoutines: a.evalRoutines, Token: cfg.Server.Token, HATokenRepair: a.haFromSetup, Conversation: a.engine, Store: a.store, Version: version, InstanceID: a.instanceID(),
		Logger: a.log, TurnTimeout: longestTimeout(cfg), Checks: a.healthChecks(),
		Persons: a.persons, Places: a.messagePlaces, Ask: a.ask, HAUser: a.haUser, Tasks: a.tasks,
		Problems: a.allProblems, RepairLang: a.haLang, Diagnostics: a.diagnosticsFile, Cleanup: a.cleanup, CallNote: a.callNote, ExposedHash: a.exposedHash, IntegrationVersions: a.integrationVersions, Recorder: a.recorderTold, RunsAsApp: runsAsApp(), LatestRelease: a.latestRelease, Agents: a.agents, StartSkill: a.startSkill, RunJob: a.jobStarter(), Rooms: a.roomAreas,
		Backup: func(ctx context.Context, w io.Writer) error { return backup.Make(ctx, a.backupMira(), w) },
		Logins: a.oauth,
		Restore: func(ctx context.Context, r io.Reader) (any, error) {
			res, err := backup.Restore(ctx, a.backupMira(), r)
			if err != nil {
				return nil, err
			}
			a.log.Info("snapshot restored; starting anew", "from", res.Created, "version", res.Version, "config", res.Config)
			// Everything is read again at the start, the database put in place:
			// once the answer is written (Restored).
			return res, nil
		},
		Restored: a.restart,
	}
	if a.ha != nil { // a nil *Client would be a non-nil HA
		opts.HA = a.ha
	}
	if a.mail != nil {
		opts.Mail = a.mail
	}
	if a.inbox != nil {
		opts.MailInbox = a.inbox
		if a.inbox.PaperlessOn() {
			opts.Inbox = a.inbox
		}
	}
	api := haconv.New(opts)
	var compact func(context.Context) (bool, error)
	if cfg.Memory.ProfileSchedule != "" {
		compact = a.profileCompactor().Compact
	}
	// Companion services (docs/spec/companions.md).
	comp := &companions.Handler{Store: a.store, Log: a.log.With("component", "companions"), Restart: a.restart,
		Models: a.companionModels, Clock: a.clock,
		// A registered companion is up again: its skills' MCP servers connect now (decision 21).
		Wake: func(ctx context.Context, url string) {
			if a.mcp != nil {
				a.mcp.WakeUnder(ctx, url)
			}
		},
		// Mira's Home Assistant for the companion, in the answer to its registration (decision 31).
		HomeAssistant: func() (string, string) {
			ha := a.liveConfig().HA
			return ha.URL, ha.Token
		},
		// Pairing: the companion tokens, and the notification of a request in Home Assistant (decisions 49, 58).
		Tokens: a.tokens, Language: func() string { return string(a.lang) }}
	if a.ha != nil {
		comp.Notify = func(ctx context.Context, id, title, message string) error {
			return a.ha.CallService(ctx, "persistent_notification", "create",
				map[string]any{"notification_id": id, "title": title, "message": message}, nil)
		}
		comp.Dismiss = func(ctx context.Context, id string) error {
			return a.ha.CallService(ctx, "persistent_notification", "dismiss", map[string]any{"notification_id": id}, nil)
		}
	}
	uiOpts := ui.Options{
		StartPersona:   a.startPersona,
		CharacterStart: a.characterStart,
		TelegramBots: func(ctx context.Context) ([]ui.TelegramBot, error) {
			bots, err := a.telegramBots(ctx)
			out := make([]ui.TelegramBot, 0, len(bots))
			for _, b := range bots {
				out = append(out, ui.TelegramBot{ID: b.ID, Title: b.Title})
			}
			return out, err
		},
		Companions: comp,
		Token:      cfg.Server.Token, Sections: config.UISections, Config: uiConfig{a: a, runCtx: runCtx},
		Diagnostics: a.diagnosticsFile, Diagnose: a.diagnoseView, UrgentCalls: a.urgentCallsView, Usage: a.usageSwitch(), ModelUsage: a.modelUsageView, Bulletins: bulletinBoard{a},
		GettingToKnow: cfg.Memory.GettingToKnow,
		Store:         a.store, Entities: a.uiEntities, CompactProfile: compact, Logger: a.log, Version: version,
		SetExposed: a.setExposed, SetLogins: a.setLogins, Phone: a.phonePage, Connections: connections{a: a}, Setup: setupCalls{a: a}, Try: starlarkTry{a: a}, Jobs: jobs{a: a},
		Tokens: a.tokens,
		Persons: func() []string {
			keys := make([]string, 0, len(a.persons()))
			for k := range a.persons() {
				keys = append(keys, k)
			}
			return keys
		},
		PersonOfHAUser: a.personOfHAUser,
		People: func() []ui.PersonInfo {
			var out []ui.PersonInfo
			for key, p := range a.persons() {
				out = append(out, ui.PersonInfo{Key: key, Name: p.Name, Entity: p.Entity})
			}
			return out
		},
		AreaName: func(id string) string { return a.structure.Snapshot().AreaNames[id] },
		Tasks:    a.tasks, Threads: a.threads, Catalog: a.catalog, CheckModel: a.checkModel, Editor: a.editor(),
		Schedules: a.schedules(),
		Plans: func(ctx context.Context) ([]ui.Plan, error) {
			list, err := a.threads.Plans(ctx)
			out := make([]ui.Plan, 0, len(list))
			for _, p := range list {
				out = append(out, ui.Plan{ID: p.ID, Target: p.Target, Request: p.Request, Place: p.Place, Plan: p.Plan,
					Done: p.Done, Steps: p.Steps, Finished: p.Finished,
					Started: p.Started.In(time.Local).Format("15:04"), Updated: p.Updated.In(time.Local).Format("15:04")})
			}
			return out, err
		},
	}
	if a.speaker != nil { // a nil *Client would be a non-nil Voices
		uiOpts.Voices = a.speaker
		uiOpts.VoiceThreshold = func(person string) float64 { return a.voiceThreshold(a.persons(), person) }
	}

	page := ui.New(uiOpts)
	// Every route goes through internal/api, so the service can describe
	// itself (docs/spec/openapi.md); pairing anew and changing the model
	// from Home Assistant (docs/spec/setup.md); remote agents push with the
	// token of their call, not the service's (docs/spec/remote-agents.md, E).
	mux := routes.Mux(routes.Parts{Integration: api, Page: page,
		Setup: &setup.Handler{Store: a.store, Token: cfg.Server.Token, ID: a.instanceID(), Version: version,
			Pairing: a.pairing, Model: cfg.Main().Model, Restart: a.restart, Log: a.log,
			Config: config.File{Path: a.configPath, Secrets: config.DefaultSecrets()}},
		Companions: comp,
		Push:       func(w http.ResponseWriter, r *http.Request) { a.remote.ServePush(w, r) },
		Version:    version, Log: a.log})
	// An integration older than this service: ask Home Assistant to look
	// for its update at once (docs/spec/versions.md, Both updates offered
	// together).
	var watch *updates.Watcher
	if a.ha != nil {
		watch = &updates.Watcher{Version: version, HA: a.ha, Log: a.log.With("component", "updates")}
	}
	// Every call passes the check of the access tokens first
	// (docs/spec/access-tokens.md).
	// Each route's right (docs/spec/permissions.md); a route without one is
	// a fault of the code (TestPM01 catches it): named tokens may then call
	// nothing, and the log says why.
	if rr, err := access.NewRouteRights(mux.AllRoutes()); err != nil {
		a.log.Error("the routes' rights could not be read; named tokens may call nothing", "error", err)
	} else {
		a.tokens.SetRoutes(rr)
	}
	checked := a.tokens.Check(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		watch.Seen(r.Context(), r.Header.Get(ui.HeaderIntegration))
		checked.ServeHTTP(w, r)
	})
}

// uiEntities lists the known entities for autocompletion.
func (a *app) uiEntities() []ui.Entity {
	snap := a.structure.Snapshot()
	out := make([]ui.Entity, 0, len(snap.EntityNames))
	for id, names := range snap.EntityNames {
		e := ui.Entity{ID: id, Area: snap.AreaNames[snap.EntityArea[id]]}
		for _, n := range names {
			if n != id {
				e.Name = n
				break
			}
		}
		out = append(out, e)
	}
	return out
}

func (a *app) healthChecks() map[string]haconv.HealthCheck {
	checks := map[string]haconv.HealthCheck{
		"llm": a.llm.Health,
		// further models, as "llm:smart"; for a cloud model this lists its
		// models, which costs nothing
		"mcp": func(context.Context) error {
			var down []string
			for _, s := range a.mcp.Status() {
				if !s.Connected {
					down = append(down, s.Name)
				}
			}
			if len(down) > 0 {
				return fmt.Errorf("not connected: %s", strings.Join(down, ", "))
			}
			return nil
		},
	}
	for name, c := range a.models {
		checks["llm:"+name] = c.Health
	}
	checks["home_assistant"] = func(context.Context) error {
		if !a.ha.Connected() {
			return errors.New("not connected")
		}
		return nil
	}
	return checks
}

func (a *app) profileCompactor() *profile.Compactor {
	return profile.New(profile.Options{
		Lang:  a.lang,
		Store: a.store, Assessor: a.profileCompact(),
		MaxChars: a.cfg.Memory.MaxProfileChars, Logger: a.log,
		OnChange: func() { a.warmup("profile_changed") },
	})
}

// profileJob is the name of Mira's own schedule that rebuilds the profiles.
const profileJob = "profile"

// gettingToKnowTools are a person's two switches, offered only while getting
// to know is on (docs/spec/getting-to-know.md, decisions 1, 23).
func gettingToKnowTools(cfg config.Config, lang i18n.Lang, st *store.Store) []tools.InternalTool {
	if !cfg.Memory.GettingToKnow {
		return nil
	}
	return learning.Tools(lang, st)
}

// quietAt says whether a time is in the quiet hours (no talking point then,
// docs/spec/getting-to-know.md, step 4 of What it does).
func quietAt(q config.QuietHours) func(time.Time) bool {
	return func(t time.Time) bool {
		m := t.Hour()*60 + t.Minute()
		from, to := q.From.MinutesOfDay(), q.To.MinutesOfDay()
		switch {
		case from == to:
			return false
		case from < to:
			return m >= from && m < to
		default:
			return m >= from || m < to // wraps midnight
		}
	}
}

// learnJob is the name of Mira's own schedule that learns every hour
// (docs/spec/getting-to-know.md, decision 12).
const learnJob = "learning"

// threadLearned keeps how a thread ended in the learning log while getting
// to know is on; not a thread in a private area (decision 31).
func (a *app) threadLearned(ctx context.Context, th store.Thread, persons []string, summary string) {
	if !a.cfg.Memory.GettingToKnow || a.learning == nil {
		return
	}
	area := th.Area
	if id, ok := strings.CutPrefix(th.Place, "area:"); ok {
		area = id
	}
	private := area != "" && a.structure.Snapshot().Private[area]
	a.learning.NoteThread(ctx, clock.Or(a.clock).Now(), th.ID, private, persons, summary)
}

// learner is the learning run (docs/spec/getting-to-know.md).
func (a *app) learner() *learning.Learner {
	return &learning.Learner{Store: a.store, Ask: a.memoryLearn(), Step: a.store.AddAgentStep,
		Now: clock.Or(a.clock).Now, Loc: time.Local, Lang: a.lang, Log: a.log.With("component", "learning"),
		Name: func(p string) string { return a.persons()[p].Name }}
}

// firstLearningRuns gives each known person without one their first run
// after switching on (decision 13); one that fails is tried at the next
// start, and the person's next hour with rows makes up for it meanwhile.
func (a *app) firstLearningRuns(ctx context.Context) error {
	learner := a.learner()
	for person := range a.persons() {
		done, err := a.store.FirstRunDone(ctx, person)
		if err != nil {
			a.log.Warn("getting to know: could not read whether the first run was made", "person", person, "error", err)
			continue
		}
		if done {
			continue
		}
		if err := learner.First(ctx, person); err != nil {
			a.log.Warn("getting to know: the first run failed; tried again at the next start", "person", person, "error", err)
		}
	}
	return nil
}

// runProfile compacts the profile now and prints it.
func runProfile(parent context.Context, cfg config.Config) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	a, err := build(ctx, cfg, buildOptions{})
	if err != nil {
		return err
	}
	defer a.close()
	defer cancel()
	changed, err := a.profileCompactor().Compact(ctx)
	if err != nil {
		return err
	}
	text, _, err := a.store.Profile(ctx, store.OwnerHouse)
	if err != nil {
		return err
	}
	fmt.Println(text)
	state := "unchanged"
	if changed {
		state = "updated"
	}
	fmt.Printf("\n[profile %s]\n", state)
	return nil
}

// runSkill runs a skill's schedule now, as at its time, and prints the
// message it queued, if any.
func runSkill(parent context.Context, cfg config.Config, name string, index int) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	a, err := build(ctx, cfg, buildOptions{})
	if err != nil {
		return err
	}
	defer a.close()
	defer cancel()
	sk, ok := a.skills.Get(name)
	if !ok {
		return fmt.Errorf("skill %s is not on (skills.%s in mira.yaml)", name, name)
	}
	// Home Assistant's persons, as the running service has them, for
	// schedules that run per person.
	if _, err := a.people.refresh(ctx, a.ha); err != nil {
		a.log.Warn("could not read the persons from home assistant", "error", err)
	}
	runner := &skills.Runner{Set: a.skills, Tasker: a.engine, Store: a.store, Logger: a.log, People: a.briefingPeople, PersonNamed: a.personNamed, LangOf: a.jobLang}
	queued, err := runner.RunJob(ctx, sk, index)
	if err != nil {
		return err
	}
	if !queued {
		fmt.Println("[nothing to report]")
		return nil
	}
	list, err := a.store.ListMessages(ctx, store.MessageFilter{States: []string{store.MessagePending}, Limit: 1})
	if err != nil || len(list) == 0 {
		return err
	}
	fmt.Printf("%s\n\n[message queued, importance %d]\n", list[0].Spoken, list[0].Importance)
	return nil
}

func runChat(parent context.Context, cfg config.Config, ch config.Channel, session, device, text string) error {
	if ch != config.ChannelVoice && ch != config.ChannelTelegram {
		return fmt.Errorf("-channel must be voice or telegram, not %q", ch)
	}
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	a, err := build(ctx, cfg, buildOptions{})
	if err != nil {
		return err
	}
	defer a.close()
	defer cancel()

	resp, err := a.engine.Handle(ctx, conversation.Request{
		Channel: ch, ConversationID: session, DeviceID: device, Text: text,
	})
	if err != nil {
		return err
	}
	fmt.Println(resp.Text)
	fmt.Printf("\n[session %s:%s · %d tool rounds · prompt %d tokens, %d from cache · prefix %s]\n",
		ch, resp.ConversationID, resp.ToolRounds, resp.PromptTokens, resp.CachedTokens, resp.PrefixHash)
	return nil
}

// otlpEndpoint accepts the URL form from the config example and returns the
// host:port the gRPC exporter wants.
func otlpEndpoint(s string) string {
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "https://")
	return strings.TrimRight(s, "/")
}

// setProblems logs each skill that did not start in plain words and keeps
// them for /v1/status.
func (a *app) setProblems(list []skills.Problem) {
	a.problems = nil
	for _, p := range list {
		text := p.Text(a.haLang())
		a.log.Warn("skill not started", "skill", p.Skill, "problem", text)
		a.problems = append(a.problems, haconv.Problem{Source: "skill", Name: p.Skill, Text: text})
	}
}

// exposedIn lists the entities of a domain prefix ("light.") that are exposed
// to Assist and in an area, sorted.
func exposedIn(snap structure.Snapshot, area, prefix string) []string {
	var out []string
	for id := range snap.ExposedEntities {
		if strings.HasPrefix(id, prefix) && snap.EntityArea[id] == area {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// actionDecision asks the hooks about a skill's action (docs/spec/hooks.md,
// Skill actions): a call of its own named skill_action, with the action and
// its data as arguments. In a turn it has the turn's facts; outside one (the
// page's yes, a field an agent filled later) the thread's person and room.
func (a *app) actionDecision(ctx context.Context, c threads.ActionCall) tools.Decision {
	if a.guard == nil {
		return tools.Decision{Outcome: tools.Allow}
	}
	ts := tools.TurnOf(ctx)
	if ts == nil {
		ts = &tools.TurnState{SessionKey: "thread", Person: c.Person, Area: c.Area}
	}
	args := map[string]any{}
	for k, v := range c.Data {
		args[k] = v
	}
	args["action"] = c.Action
	_, hasEntity := args["entity_id"]
	_, hasDomain := args["domain"]
	if !hasEntity && !hasDomain {
		// Without an entity the action's domain says what it reaches.
		domain, _, _ := strings.Cut(c.Action, ".")
		args["domain"] = domain
	}
	raw, _ := json.Marshal(args)
	spec := tools.Spec{ToolDef: prompt.ToolDef{Name: threads.SkillAction}, Skill: c.Skill}
	return a.guard.Decide(ctx, ts, spec, raw)
}

// taskEditDecision lets the hooks decide on a change of a task after the
// thread's yes (docs/spec/tasks-editing.md, Saving): in the turn of the
// yes, or for the thread's person when the yes came from the page.
func (a *app) taskEditDecision(ctx context.Context, th store.Thread, args json.RawMessage) tools.Decision {
	if a.guard == nil {
		return tools.Decision{Outcome: tools.Allow}
	}
	ts := tools.TurnOf(ctx)
	if ts == nil {
		ts = &tools.TurnState{SessionKey: "thread:" + th.ID, Person: th.Person}
	}
	spec := tools.Spec{ToolDef: prompt.ToolDef{Name: tasks.ToolEdit}}
	return a.guard.Decide(ctx, ts, spec, args)
}

// houseForRules is the house as the agent that writes a rule needs it: areas
// and persons by their keys, the entities that rules are mostly about.
func (a *app) houseForRules(snap structure.Snapshot) string {
	var b strings.Builder
	b.WriteString("## Areas (id: name)\n")
	for _, id := range slices.Sorted(maps.Keys(snap.AreaNames)) {
		fmt.Fprintf(&b, "- %s: %s\n", id, snap.AreaNames[id])
	}
	b.WriteString("\n## Persons (key: name)\n")
	persons := a.persons()
	for _, key := range slices.Sorted(maps.Keys(persons)) {
		fmt.Fprintf(&b, "- %s: %s\n", key, persons[key].Name)
	}
	b.WriteString("\n## Entities (id: name, area)\n")
	domains := []string{"lock", "alarm_control_panel", "cover", "light", "switch", "media_player", "climate", "fan", "valve"}
	for _, id := range slices.Sorted(maps.Keys(snap.EntityNames)) {
		if !slices.Contains(domains, structure.Domain(id)) {
			continue
		}
		fmt.Fprintf(&b, "- %s: %s, %s", id, snap.EntityLabel[id], snap.EntityArea[id])
		if snap.Confirm[id] {
			b.WriteString(", label mira_confirm")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// hooksDir is the household's folder of hooks: hooks/ next to mira.yaml;
// none without a file.
func hooksDir(configPath string) string {
	if configPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(configPath), "hooks")
}

func nonEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// anyModel reports whether one of the models has a setting.
// warmsAtStart says whether Mira warms a model up when it starts: one with
// warmup_on_start, or one with warm slots, which reads its prompt into a slot
// (docs/spec/warm-slot.md, step 4).
func warmsAtStart(cfg config.Config) bool {
	return anyModel(cfg, func(m config.LLM) bool { return m.WarmupOnStart || m.WarmSlots })
}

func anyModel(cfg config.Config, has func(config.LLM) bool) bool {
	for _, m := range cfg.Models {
		if has(m) {
			return true
		}
	}
	return false
}

// longestTimeout bounds a conversation request: the longest a model may
// take, whichever the conversation agents name.
// The HTTP server's limits: a request's body is small and read at once; an
// answer may wait for a whole turn with several model rounds (or an agent run
// from Home Assistant), so writing gets a generous bound that still ends a
// connection that hangs; an idle keep-alive connection is closed.
const (
	serverRead  = time.Minute
	serverWrite = 10 * time.Minute
	serverIdle  = 2 * time.Minute
)

func longestTimeout(cfg config.Config) time.Duration {
	var longest time.Duration
	for _, m := range cfg.Models {
		longest = max(longest, m.Timeout.Duration())
	}
	return longest
}

// allProblems are what did not start, and what of the skills' MCP servers
// does not work right now (docs/spec/skill-mcp.md): one that cannot be
// reached, tools a skill names that its server lacks. These come and go
// with the server.
// haServer is the MCP server of Home Assistant's Assist API: its tools are
// "ha__…", its prompt is layer 4.
const haServer = "ha"

// promptProblem is the repair's text when Home Assistant's prompt is
// missing; %v is why.
// registryProblem names the entries of Home Assistant's registries Mira
// left out, for the repair (docs/spec/parsing.md, PA-01).
// signInMissing and signInExpired: a model's subscription not signed in, or
// its sign-in refused (docs/spec/subscription-sign-in.md).
var signInMissing = map[i18n.Lang]string{
	i18n.DE: "Das Modell ist nicht mit dem Abo angemeldet. Auf Miras Seite unter Modelle „Anmelden“ wählen.",
	i18n.EN: "The model is not signed in with the subscription. Choose \"Sign in\" on Mira's page under Models.",
	i18n.IT: "Il modello non ha effettuato l'accesso con l'abbonamento. Scegli \"Accedi\" nella pagina di Mira, sotto Modelli.",
}

var signInExpired = map[i18n.Lang]string{
	i18n.DE: "Die Anmeldung des Modells beim Abo ist abgelaufen; bitte auf Miras Seite unter Modelle neu anmelden (%s).",
	i18n.EN: "The model's sign-in with the subscription has expired; please sign in again on Mira's page under Models (%s).",
	i18n.IT: "L'accesso del modello con l'abbonamento è scaduto; accedi di nuovo nella pagina di Mira, sotto Modelli (%s).",
}

var registryProblem = map[i18n.Lang]string{
	i18n.DE: "Diese Einträge kann Mira nicht lesen: %s. Ihre Namen und Räume kennt sie deshalb nicht.",
	i18n.EN: "Mira cannot read these entries: %s. So she does not know their names and rooms.",
	i18n.IT: "Mira non riesce a leggere queste voci: %s. Per questo non ne conosce i nomi e le stanze.",
}

var promptProblem = map[i18n.Lang]string{
	i18n.DE: "Der Grund: %v",
	i18n.EN: "The reason: %v",
	i18n.IT: "Il motivo: %v",
}

func (a *app) allProblems() []haconv.Problem {
	out := append([]haconv.Problem(nil), a.problems...)
	out = append(out, a.urgentProblems()...)
	if a.inboxOldToken {
		out = append(out, haconv.Problem{Source: "skill", Name: inboxSkill, Kind: "inbox_token",
			Text: "Das Kennwort fürs Postfach gilt nicht mehr. Erzeuge auf Miras Seite unter Zugangs-Tokens ein Token mit der Rolle Posteingang, trag es im Paperless-Workflow ein und lösche inbox_token beim Skill paperless."})
	}
	// Home Assistant cannot draw pictures (docs/spec/pictures.md, Errors):
	// goes away when a picture is drawn.
	// The recorder is set to keep too little for the routines
	// (docs/spec/routines.md, decision 30).
	if p, ok := a.recorder.problem(a.lang); ok {
		out = append(out, p)
	}
	if a.pictures != nil {
		if text := a.pictures.Problem(); text != "" {
			out = append(out, haconv.Problem{Source: "picture", Name: picture.Tool, Text: text})
		}
	}
	// A skill's program that could not be got (docs/spec/skill-programs.md).
	if a.programs != nil {
		for _, p := range a.programs.Problems() {
			out = append(out, haconv.Problem{Source: "skill", Name: p.Skill, Text: p.Text(a.haLang())})
		}
	}
	// A skill's blueprint or automation that did not reach Home Assistant
	// (docs/spec/skill-files.md, Errors): the skill runs without it.
	if a.skillHA != nil {
		for _, p := range a.skillHA.Problems(a.haLang()) {
			out = append(out, haconv.Problem{Source: "skill", Name: p.Skill, Text: p.Text(a.haLang())})
		}
	}
	for _, p := range a.hooks.Problems() {
		out = append(out, haconv.Problem{Source: "hook", Name: p.File, Text: p.Text})
	}
	// The skill anrufbeantworter without Mira FRITZ!Box, likewise.
	if a.voicemail != nil && a.voicemailOn() && a.voicemail.Missing() {
		out = append(out, haconv.Problem{Source: "skill", Name: voicemail.Skill, Text: a.voicemail.MissingText()})
	}
	// The skill telefon without Mira FRITZ!Box: goes away once it is there.
	if a.phonebook != nil && a.phonebook.IsOn() && a.phonebook.Status().Missing {
		out = append(out, haconv.Problem{Source: "skill", Name: phoneSkill, Text: phone.MissingText(a.haLang())})
	}
	// A connection the service refused to renew (docs/spec/oauth.md,
	// Problems); one that was never made is no problem.
	if a.oauth != nil {
		for _, name := range a.oauth.Skills() {
			if a.oauth.State(name) == oauth.StateExpired {
				p := skills.NewProblem(name, skills.KindOAuthExpired, a.oauth.OAuth(name).Name)
				out = append(out, haconv.Problem{Source: "skill", Name: name, Text: p.Text(a.haLang())})
			}
		}
	}
	// A skill that takes up a kind of message without its announce
	// (docs/spec/messages.md, decisions 30 and 34).
	for _, kind := range store.KindsWithSkill() {
		if _, err := a.kindInstruction(context.Background(), kind); errors.Is(err, errNoAnnounce) {
			skill := store.KindSkill(kind)
			p := skills.NewProblem(skill, skills.KindNoAnnounce, "announce")
			out = append(out, haconv.Problem{Source: "skill", Name: skill, Text: p.Text(a.haLang())})
		}
	}
	// The setup's model of before still in the database, because mira.yaml
	// cannot take it (docs/spec/main-in-file.md, decision 3).
	if a.mainMoveErr != nil {
		out = append(out, haconv.Problem{Source: "model_file", Name: config.MainModel, Text: a.mainMoveErr.Error()})
	}
	// A model whose subscription is not signed in (docs/spec/subscription-sign-in.md).
	for _, name := range a.subscribedModels() {
		switch st := a.signin.Status(name); st.State {
		case signin.StateNone, signin.StateFailed:
			out = append(out, haconv.Problem{Source: "model", Name: name, Text: i18n.Pick(signInMissing, a.haLang())})
		case signin.StateExpired:
			out = append(out, haconv.Problem{Source: "model", Name: name, Text: fmt.Sprintf(i18n.Pick(signInExpired, a.haLang()), st.Error)})
		}
	}
	// A model that failed for its key or its address (docs/spec/models.md, When a model fails).
	if a.engine != nil {
		for _, p := range a.engine.ModelProblems(a.haLang()) {
			out = append(out, haconv.Problem{Source: "model", Name: p.Model, Text: p.Text})
		}
	}
	// Entries of Home Assistant's registries Mira cannot read, as long as
	// they cannot (docs/spec/parsing.md, PA-01).
	if a.ha != nil {
		if left := a.ha.LeftOut(); len(left) > 0 {
			slices.Sort(left)
			out = append(out, haconv.Problem{Source: "registry", Name: "registry",
				Text: fmt.Sprintf(i18n.Pick(registryProblem, a.haLang()), strings.Join(left, ", "))})
		}
	}
	// Without Home Assistant's prompt Mira does not answer (docs/spec/context.md, 1.2).
	if a.assist != nil {
		if err := a.assist.Problem(); err != nil {
			out = append(out, haconv.Problem{Source: "ha", Name: "prompt", Text: fmt.Sprintf(i18n.Pick(promptProblem, a.haLang()), err)})
		}
	}
	// A remote agent whose card cannot be read or asks what Mira cannot do
	// (docs/spec/remote-agents.md, A.4); one waiting for the skill's
	// connection is none.
	if a.remote != nil {
		for _, st := range a.remote.Status() {
			if st.Problem != nil {
				out = append(out, haconv.Problem{Source: "skill", Name: st.Skill, Text: st.Problem.Text(a.haLang())})
			}
		}
	}
	if a.mcp == nil {
		return out
	}
	for _, st := range a.mcp.Status() {
		if st.Skill == "" || st.NoConnection {
			continue
		}
		var p skills.Problem
		switch {
		case !st.Connected:
			p = skills.NewProblem(st.Skill, skills.KindMCPDown, st.Error)
		case len(st.Missing) > 0:
			p = skills.NewProblem(st.Skill, skills.KindMCPTools, strings.Join(st.Missing, ", "))
		default:
			continue
		}
		out = append(out, haconv.Problem{Source: "skill", Name: st.Skill, Text: p.Text(a.haLang())})
	}
	return out
}

// hiddenCalendarTool is Home Assistant's calendar__get_events: its dates come
// without weekday, and a model that works one out itself said "Monday" for a
// Tuesday (issue 7); calendar_events writes it (docs/spec/calendar.md,
// decision 6).
func hiddenCalendarTool(qualified string) bool {
	server, name := prompt.SplitQualifiedName(qualified)
	return server == haServer && name == "calendar__get_events"
}

// calendarTools are calendar_events for every turn and calendar_create, the
// one tool to enter an event, for the skills that name it
// (docs/spec/calendar.md, Adding): the inbox.
func (a *app) calendarTools() []tools.InternalTool {
	return []tools.InternalTool{a.calendar.Tool(a.lang)}
}

type takeClash struct{ kind, skill, other string }

// kindTakers are the kinds the skills take, by kind; a kind two skills take
// is left out, and each of the two is a clash.
func kindTakers(started []skills.Skill) (map[string]string, []takeClash) {
	by := map[string][]string{}
	for _, sk := range started {
		if sk.Takes != "" {
			by[sk.Takes] = append(by[sk.Takes], sk.Name)
		}
	}
	out := map[string]string{}
	var clash []takeClash
	for kind, names := range by {
		if len(names) == 1 {
			out[kind] = names[0]
			continue
		}
		sort.Strings(names)
		for i, n := range names {
			clash = append(clash, takeClash{kind, n, names[(i+1)%len(names)]})
		}
	}
	sort.Slice(clash, func(i, j int) bool { return clash[i].kind+clash[i].skill < clash[j].kind+clash[j].skill })
	return out, clash
}

// errNoAnnounce is a started skill that takes up a kind of message without
// its announce.
var errNoAnnounce = errors.New("the skill has no metadata.mira.announce")

// kindInstruction is the announce of the skill that takes up a kind of
// message, in Mira's language (docs/spec/messages.md, decisions 30 and 34):
// how the model words its announcement. An error when the skill is not
// started or has no announce.
func (a *app) kindInstruction(_ context.Context, kind string) (string, error) {
	name := store.KindSkill(kind)
	if name == "" {
		return "", fmt.Errorf("the kind %q is taken up by no skill", kind)
	}
	for _, sk := range a.skillsWithAgents() {
		if sk.Name != name {
			continue
		}
		if text := sk.AnnounceIn(a.lang); text != "" {
			return text, nil
		}
		return "", fmt.Errorf("skill %s (%s): %w", name, filepath.Join(sk.Dir, "SKILL.md"), errNoAnnounce)
	}
	return "", fmt.Errorf("the skill %s, which takes up the kind %q, is not started", name, kind)
}

// companionModels are Mira's models for a companion's completion
// (docs/spec/companions.md, decisions 13 to 20): each model's settings and
// its client, the key staying in Mira.
func (a *app) companionModels() map[string]companions.Model {
	out := make(map[string]companions.Model, len(a.models))
	for name, c := range a.models {
		m, ok := a.cfg.Model(name)
		if !ok || m.IsDecision() {
			// A decision model writes no completion
			// (docs/spec/decision-models.md, decision 3).
			continue
		}
		out[name] = companions.Model{Settings: m, Client: c}
	}
	return out
}

// starlarkSkills are the skills whose tools.star becomes tools: those of the
// conversation, and every target's too, whose finish tool may be one of them
// though the skill is never opened (docs/spec/api-tools.md, decision 23).
func starlarkSkills(loaded, targets []skills.Skill) []skills.Skill {
	out := slices.Clone(loaded)
	for _, sk := range targets {
		if !slices.ContainsFunc(loaded, func(l skills.Skill) bool { return l.Name == sk.Name }) {
			out = append(out, sk)
		}
	}
	return out
}

// runThreadTool runs a tool of a target's skill for the finish tool
// (docs/spec/threads.md, finishes): through the registry, once it is built,
// as Mira's own call with the thread's yes as its confirmation; thirdParty
// marks the call as after third-party text (docs/spec/skill-mcp.md,
// decision 8; docs/spec/inbox.md, decision 41).
func (a *app) runThreadTool(ctx context.Context, name string, args json.RawMessage, thirdParty bool, thread string) (string, bool, error) {
	reg := a.reader.reg.Load()
	if reg == nil {
		return "", true, fmt.Errorf("Mira's tools are not ready yet for %s", name)
	}
	// The thread's id tells the server this is a thread's finish, after the
	// person's yes (docs/spec/private-choices.md, decision 15).
	return reg.Execute(mcp.WithThread(mcp.WithThirdParty(ctx, thirdParty), thread), tools.Invocation{Name: name, Args: args})
}

// aiTaskModels are the models the integration offers as ai_task entities,
// by name, each with its kind (docs/spec/generation-tasks.md, decision 4).
func aiTaskModels(cfg config.Config) []haconv.StatusModel {
	out := []haconv.StatusModel{}
	for _, name := range sortedNames(cfg.Models) {
		m := cfg.Models[name]
		kind := config.KindGeneration
		if m.IsDecision() {
			kind = config.KindDecision
		}
		out = append(out, haconv.StatusModel{Name: name, Model: m.Model, Privacy: m.Privacy, Kind: kind})
	}
	return out
}

// generate is POST /v1/generate's work: Home Assistant's task on one of
// Mira's generation models (docs/spec/generation-tasks.md).
func (a *app) generate(ctx context.Context, name, instructions string, schema json.RawMessage) (any, error) {
	data, _, err := a.agents.GenerateOn(ctx, name, instructions, schema, agent.CallContext{Origin: agent.FromAutomation})
	return data, err
}

// jobLang is the language a job runs in (docs/spec/i18n.md, step 4): the
// person's last for a job for one person, else the language last spoken in
// the house.
func (a *app) jobLang(ctx context.Context, person string) i18n.Lang {
	if a.langs == nil {
		return a.lang
	}
	if person == "" {
		return a.langs.Last(ctx)
	}
	return a.langs.ForPerson(ctx, person)
}

// haLang is Home Assistant's server language (docs/spec/i18n.md, decisions
// 13 and 14): what Mira writes into Home Assistant and her repairs; the
// language at the start where it was not read (tests).
func (a *app) haLang() i18n.Lang {
	if a.serverLang == "" {
		return a.lang
	}
	return a.serverLang
}

// places are the parts of the house a message can go to: the rooms of the
// configuration now, with the floors and labels of the house structure
// (docs/spec/room-receiver.md).
func (a *app) messagePlaces() places.Places {
	return places.New(a.roomAreas(), a.structure.Snapshot())
}
