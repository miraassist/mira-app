package haconv

import (
	"net/http"

	"github.com/miraassist/mira-app/internal/api"
	"github.com/miraassist/mira-app/internal/backup"
	"github.com/miraassist/mira-app/internal/diag"
	"github.com/miraassist/mira-app/internal/inbox"
	"github.com/miraassist/mira-app/internal/mailcal"
	"github.com/miraassist/mira-app/internal/oauth"
	"github.com/miraassist/mira-app/internal/question"
	"github.com/miraassist/mira-app/internal/removal"
	"github.com/miraassist/mira-app/internal/tasks"
)

// routes registers the integration's interface (docs/spec/openapi.md).
func (s *Server) routes() {
	m := s.mux
	const tag = api.TagIntegration
	m.Handle(api.Route{Method: http.MethodGet, Path: "/v1/health", Right: api.StatusRead, Tag: tag,
		Summary: "The service's state, version and id, and its dependencies' checks", Response: Health{}}, s.health)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/conversation", Right: api.Conversation, Tag: tag,
		Summary:     "A turn: what the satellite or the chat heard, Mira's answer",
		Description: "With stream true, the answer is application/x-ndjson: for voice one line per piece and per tool call (docs/spec/streaming.md), for Telegram drafts and complete parts as Telegram's HTML (docs/spec/telegram-streaming.md), then the whole answer.",
		Request:     conversationRequest{}, Response: conversationResponse{}, Errors: []int{400, 502}}, s.conversation)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/conversation/reset", Right: api.Conversation, Tag: tag,
		Summary: "Forget a conversation's history", Request: ConversationReset{}, Response: ResetDone{}, Errors: []int{400, 500}}, s.resetConversation)
	m.Handle(api.Route{Method: http.MethodGet, Path: "/v1/status", Right: api.StatusRead, Tag: tag,
		Summary: "What waits, quiet mode, problems for the repairs", Response: Status{}, Errors: []int{500},
		Query: []api.Param{{Name: "music_assistant", Description: "Music Assistant's version when it is loaded, for the usage report; heard only from the integration (docs/spec/usage-reports.md, decision 21)"}, {Name: "fritz", Description: "Mira FRITZ!Box's version when it is set up, for the bulletins; heard only from the integration (docs/spec/bulletins.md, step 9)"},
			{Name: "recorder_keep_days", Description: "How many days Home Assistant's recorder is set to keep (purge_keep_days), for the routines' repair; heard only from the integration, like the next two (docs/spec/routines.md, step 8)"},
			{Name: "recorder_auto_purge", Description: "Whether the recorder deletes old states at all: true or false"},
			{Name: "recorder_oldest", Description: "The time of the recorder's oldest state in seconds since the epoch; left out without one"}}}, s.status)
	m.Handle(api.Route{Method: http.MethodGet, Path: "/v1/diagnostics", Right: api.DiagnosticsRead, Tag: tag,
		Summary: "The diagnostics file, without personal data (docs/spec/diagnostics.md)", Response: diag.File{}, Errors: []int{404}}, s.diagnostics)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/cleanup", Right: api.ServiceSetup, Tag: tag,
		Summary:     "Delete Mira's automations, skill scripts and blueprints in Home Assistant (docs/spec/removal.md)",
		Description: "The integration calls it when it is removed, before /v1/unpair; answers when done. 503: Home Assistant is not connected, nothing deleted.",
		Response:    removal.Result{}, Errors: []int{404, 503}}, s.cleanup)
	m.Handle(api.Route{Method: http.MethodPut, Path: "/v1/quiet_mode", Right: api.QuietModeSet, Tag: tag,
		Summary: "Turn quiet mode on or off", Request: QuietModeRequest{}, Response: QuietMode{}, Errors: []int{400, 500}}, s.quietMode)
	m.HandleIf(s.opts.Rooms != nil, api.Route{Method: http.MethodPut, Path: "/v1/rooms/{area}/quiet_mode", Right: api.QuietModeSet, Tag: tag, Only: "with rooms",
		Summary:     "Turn a room's quiet mode on or off (docs/spec/room-quiet.md)",
		Description: "404: the area is no room (an area with a satellite).",
		Request:     QuietModeRequest{}, Response: RoomQuietMode{}, Errors: []int{400, 404, 500}}, s.roomQuietMode)
	m.HandleIf(s.opts.RunJob != nil, api.Route{Method: http.MethodPost, Path: "/v1/jobs/{skill}/{job}/run", Right: api.JobsRun, Tag: api.TagSkills, Only: "with scheduled jobs",
		Summary:     "mira.run_job: start a scheduled job now (docs/spec/run-job.md)",
		Description: "Queued as \"run now\" on the page: also a job that is off. 202 at once; the run's result is the job's message. 404: no such skill or job; 400: the job's issue; 409: it runs or waits already.",
		Response:    JobStarted{}, Status: http.StatusAccepted, Errors: []int{400, 404, 409}}, s.runJob)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/messages", Right: api.MessagesSend, Tag: tag,
		Summary:     "Leave a message for a person or the house",
		Description: "201 when the message was made, 200 when it was there already.",
		Request:     messageRequest{}, Response: MessageMade{}, Errors: []int{400, 500}}, s.addMessage)
	m.HandleIf(s.opts.Ask != nil, api.Route{Method: http.MethodPost, Path: "/v1/questions", Right: api.MessagesSend, Tag: tag, Only: "with threads",
		Summary:     "mira.ask: an automation's question, its answer later as the event mira_answer (docs/spec/automation-question.md)",
		Description: "201 with the question's id at once. 400: a field is wrong (named); 503: the skill frage is off.",
		Request:     question.Request{}, Response: question.Asked{}, Status: http.StatusCreated, Errors: []int{400, 500, 503}}, s.ask)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/assess", Right: api.TasksJudge, Tag: tag,
		Summary: "mira.assess: judge a situation for an automation, maybe notify", Request: tasks.Request{}, Response: tasks.Verdict{},
		Errors: []int{400, 503}}, s.assess)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/decide", Right: api.TasksJudge, Tag: tag,
		Summary: "mira.decide: a yes or no for an automation", Request: tasks.Request{}, Response: tasks.Decision{},
		Errors: []int{400, 503}}, s.decide)
	m.HandleIf(s.opts.Evaluate != nil, api.Route{Method: http.MethodPost, Path: "/v1/evaluate", Right: api.ModelsEvaluate, Tag: tag, Only: "with the agent runtime",
		Summary:     "ai_task.evaluate on one of Mira's decision models (docs/spec/decision-models.md)",
		Description: "404: the model is no decision model of Mira's; 400: the task cannot be asked; 502: the model failed, with why.",
		Request:     EvaluateRequest{}, Response: EvaluateResponse{}, Errors: []int{400, 404, 502}}, s.evaluate)
	m.HandleIf(s.opts.Generate != nil, api.Route{Method: http.MethodPost, Path: "/v1/generate", Right: api.ModelsGenerate, Tag: tag, Only: "with the agent runtime",
		Summary:     "ai_task.generate_data on one of Mira's generation models (docs/spec/generation-tasks.md)",
		Description: "404: the model is no generation model of Mira's; 400: the task cannot be asked; 502: the model failed, with why.",
		Request:     GenerateRequest{}, Response: GenerateResponse{}, Errors: []int{400, 404, 502}}, s.generate)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/check", Right: api.TasksJudge, Tag: tag,
		Summary: "mira.check: look at a group of entities", Request: tasks.CheckCall{}, Response: tasks.CheckAnswer{},
		Errors: []int{400, 502, 503}}, s.check)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/mail", Right: api.MailDeliver, Tag: tag,
		Summary:     "A mail of an IMAP device, for the mail calendar or the inbox",
		Description: "202 with {queued} when the mail is the inbox's.",
		Request:     mailcal.Mail{}, Response: mailcal.Outcome{}, Errors: []int{400, 404, 422, 500}}, s.mail)
	agents := s.opts.Agents != nil
	m.HandleIf(agents, api.Route{Method: http.MethodPost, Path: "/v1/agent", Right: api.AgentsRun, Tag: tag, Only: "with agents",
		Summary: "mira.agent: run one of Mira's agents", Request: agentRequest{}, Response: agentResponse{},
		Errors: []int{400, 404}}, s.callAgent)
	m.HandleIf(agents, api.Route{Method: http.MethodPost, Path: "/v1/agent/result", Right: api.AgentsRun, Tag: tag, Only: "with agents",
		Summary: "The result of an agent's call that ran on", Request: AgentCall{}, Response: agentResponse{},
		Errors: []int{400, 404, 500}}, s.agentResult)
	m.HandleIf(agents, api.Route{Method: http.MethodPost, Path: "/v1/agent/cancel", Right: api.AgentsRun, Tag: tag, Only: "with agents",
		Summary: "Cancel an agent's call", Request: AgentCall{}, Response: AgentCancelled{}, Errors: []int{400}}, s.cancelAgent)
	m.HandleIf(s.opts.StartSkill != nil, api.Route{Method: http.MethodPost, Path: "/v1/agent/skill", Right: api.AgentsRun, Tag: api.TagSkills,
		Only:    "with skills that start from Home Assistant",
		Summary: "Start a skill's thread (mira.agent with skill)", Request: SkillStart{}, Response: SkillStarted{},
		Errors: []int{400, 500}}, s.startSkill)
	m.HandleIf(s.opts.Eval, api.Route{Method: http.MethodPost, Path: "/v1/eval/reset", Right: api.EvalReset, Tag: tag, Only: "in eval mode (docs/spec/evals.md), for tests",
		Summary: "Empty Mira's state between eval scenarios", Request: EvalReset{}, Response: Done{}, Errors: []int{400, 500}}, s.evalReset)
	logins := s.opts.Logins != nil
	m.HandleIf(logins, api.Route{Method: http.MethodGet, Path: "/v1/oauth/{skill}", Right: api.SkillsConnect, Tag: api.TagSkills, Only: "with skills' connections",
		Summary: "What the integration starts a skill's login with", Response: oauth.Login{}, Errors: []int{404, 422}}, s.oauthLogin)
	m.HandleIf(logins, api.Route{Method: http.MethodPut, Path: "/v1/oauth/{skill}/token", Right: api.SkillsConnect, Tag: api.TagSkills, Only: "with skills' connections",
		Summary: "Hand over a skill's login", Request: oauth.Handover{}, Response: Connected{}, Errors: []int{400, 404, 422}}, s.oauthToken)
	withBackup := s.opts.Backup != nil
	m.HandleIf(withBackup, api.Route{Method: http.MethodGet, Path: "/v1/backup", Right: api.ServiceBackup, Tag: tag, Only: "with backups",
		Summary: "Mira's snapshot for Home Assistant's backup (not with a partner token)", Response: "", ResponseMedia: "application/gzip",
		Errors: []int{403, 500}}, s.backup)
	m.HandleIf(withBackup, api.Route{Method: http.MethodPost, Path: "/v1/restore", Right: api.ServiceBackup, Tag: tag, Only: "with backups",
		Summary: "Put a snapshot in place; the service starts anew (not with a partner token)", Request: "", RequestMedia: "application/gzip",
		Response: backup.Result{}, Errors: []int{400, 403, 500}}, s.restore)
	m.Before(api.Route{Method: http.MethodPost, Path: InboxPath, Tag: tag, Right: api.InboxDeliver,
		Summary:     "Paperless's webhook for the inbox (docs/spec/inbox.md)",
		Description: "Takes an access token with the role inbox (made on Mira's page, section access tokens) as bearer; it cannot sign.",
		Request:     inbox.Webhook{}, Response: inbox.Queued{}, Status: http.StatusAccepted, Errors: []int{400, 401, 404, 405}})

	// Home Assistant through Mira's interface (docs/spec/ha-api.md).
	m.Handle(api.Route{Method: http.MethodGet, Path: "/v1/ha/states/{entity_id}", Right: api.HARead, Tag: api.TagHA,
		Summary:     "One entity's state as Home Assistant gives it",
		Description: "Home Assistant's GET /api/states/<entity_id>, with Mira's token, passed on unchanged. One request, no retry.",
		Response:    HAState{}, Errors: []int{400, 404, 502, 503}}, s.haState)
	m.Handle(api.Route{Method: http.MethodPost, Path: "/v1/ha/services/{domain}/{service}", Right: api.HAAct, Tag: api.TagHA,
		Summary: "Call a Home Assistant action with Mira's connection",
		Description: "The body is the action's data as Home Assistant takes it, the target inside it (entity_id, area_id, …): " +
			"each action takes its own fields, so it is an open object, passed on unchanged. " +
			"With return_response, the answer holds the action's response as it came. Tried once; no hooks.",
		Query:   []api.Param{{Name: "return_response", Description: "Present: ask for the action's response."}},
		Request: HAActionData{}, Response: HAActionResult{}, Errors: []int{400, 502, 503}}, s.haService)
}
