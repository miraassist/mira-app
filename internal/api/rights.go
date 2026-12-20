package api

// Right is a named permission of the service's interface; every route
// belongs to exactly one (docs/spec/permissions.md, decision 1).
type Right string

// The rights of the interface (docs/spec/permissions.md, The rights).
const (
	StatusRead        Right = "status.read"
	Conversation      Right = "conversation"
	MessagesSend      Right = "messages.send"
	QuietModeSet      Right = "quiet_mode.set"
	JobsRun           Right = "jobs.run"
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
var AllRights = []Right{StatusRead, Conversation, MessagesSend, QuietModeSet, JobsRun, TasksJudge, AgentsRun, ModelsEvaluate,
	ModelsGenerate, ModelsComplete, MailDeliver, InboxDeliver, HARead, HAAct, SkillsConnect, SkillsReload,
	CompanionRegister, ServiceSetup, ServiceBackup, DiagnosticsRead, EvalReset, PageView, MeRead, MemoryOwn, MemoryAll,
	PlansOwn, MessagesOwn, VoiceOwn, VoiceAll, TasksManage, SkillsTry, ConfigEdit, AccessManage, HAConfig, MessagesAck,
	MemoryCompact}
