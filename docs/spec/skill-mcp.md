# MCP servers in skills

Status: built; step 3 (read-only per tool, decision 7) built 2026-11-24; step 4 (third-party text in a call's `_meta`, decision 8) built 2026-11-24. Step 5 (`skill_open`'s errors, decision 9) built 2026-12-10. Step 6 (Mira's own tools for a skill's agents, decision 10) built 2026-12-30. Scenarios: [skill-mcp.feature](skill-mcp.feature).

## Goal

MCP servers flood the context with tools: every tool of every server in `mcp_servers` is in the prompt of every
conversation, also when nobody needs it (Paperless-ngx's server has 44, most of them writing). Instead, a **skill can
bring its MCP server**: the server's tools are in no conversation until the skill is opened, and then only the tools
the skill names. Everything about it is in one place, the skill; a skill from the store brings its server along, and
the user only enters address and token.

## In the skill

```yaml
# skills/paperless/SKILL.md
metadata:
  mira:
    settings:
      url:   { description: Adresse des Paperless-MCP-Servers, required: true }
      token: { description: Paperless-Token, required: true, secret: true }
    mcp:
      transport: http                  # http (default) or stdio, as under mcp_servers
      url: "{{ url }}"
      token: "{{ token }}"
      web_content: true                # what it returns is third-party text
      tools: [query_documents, get_document_content]
```

```yaml
# mira.yaml: only the skill's settings, as for every skill
skills:
  paperless: { url: http://paperless-mcp:3000/mcp, token: ${PAPERLESS_TOKEN} }
```

- **The fields** are those of an entry under `mcp_servers` (`transport`, `url`, `token`, `command`, `args`, `env`,
  `read_only`, `web_content`, `confirm`), plus `tools`. The server's name is the skill's name; its tools are called
  `<skill>__<tool>` as for every MCP server.
- **Placeholders** from the skill's settings are filled in, secret ones too: they go to the connection, never into a
  prompt.
- **`tools`** names the tools the skill uses; only those are ever offered. Without it, all of the server's tools. The
  list is the control: whoever writes the skill decides what Mira may do with the server (a read-only token is not
  required).
- **`confirm`** (since 2026-11-19, [REWE shopping](rewe.md), decision 5) names the tools that run only after the
  user's yes: their calls carry `call.tool.confirm`, and `default/skill_confirm.star` asks, as `critical.star` does for a lock. A name under
  `confirm` that `tools` leaves out is a problem of the skill. A tool a server annotates as read-only needs no yes
  unless it is named here.
- **`setup`** (since 2026-11-19, [Programs for skills](skill-programs.md)) lists tools of the server only an admin
  calls on Mira's page (`tool`, `label`, `description`); a model gets one only when `tools` names it as well. A setup
  tool under `confirm` is a problem of the skill.
- **A program of the skill** (`metadata.mira.program`, [Programs for skills](skill-programs.md)): a stdio server
  whose `command` is empty starts it; `{{ data }}` is the skill's own folder.
- **`conversation: false`** keeps the tools out of the conversation: only the skill's agents and its schedules get
  them. The default is `true`. With a research agent (below) the documents never enter the conversation's history.

## When the tools are there

- **Not before the skill is opened.** The shared prefix holds no tool of a skill's server.
- **Opening the skill** (`skill_open`) in a conversation makes its tools available **for the rest of that
  conversation**, until the session expires. Another conversation does not get them.
  The same holds for the tools Mira brings herself for a skill without a server (`anrufbeantworter`, `regel`); until
  2026-10-29 only a skill with a server was noted as opened, so those tools never reached the conversation (SM-14).
- **A skill's scripts** (since 2026-11-18, by the maintainer; [Skill files](skill-files.md), decision 27): each script a
  skill declares is a tool `<skill>__<id>` of Mira's, offered as above: not in the shared prefix, with `skill_open` for
  the rest of the conversation, to the skill's schedules and agents. The script is not exposed to Assist, so Home
  Assistant's MCP server does not list it; exposed, it would be in every turn and the model would call it without
  the skill's prose.
- **A name `skill_open` cannot open** (added 2026-12-10, step 5) is the tool's error to the model, as for Mira's other
  tools (a wrong call of the model, not a failure of Mira; the model chooses again): a skill with a target that has no
  tools of its own is not in the list (it starts with `thread_start`, [Threads](threads.md), Tools and context of a
  turn), and asking for it says so: "den Skill "quiz" öffnest du nicht, er beginnt mit thread_start (target "quiz")"
  (SM-18); a name that is no switched-on skill says "einen Skill "x" gibt es nicht" (SM-19). Until then the first case
  got the second sentence, which was wrong and in German not even a sentence. When the target tools come ([Target
  tools](target-tools.md), step 3), the first sentence names the target's tool instead.
- **The skill's schedules** (`skill.task` running for that skill) get its tools.
- **A run that calls a tool it was not given** (an unknown name, or a skill's tool outside the run's skill and the
  skills its job uses) reads "Unbekanntes Werkzeug …" as the tool's result, and Mira logs a warning with the agent,
  the tool, the run's skill and the skills it uses (added 2026-11-29: the refusal was silent before).
- **Mira's own tools of a skill in the background** (added 2026-12-30, step 6): the skill's agents and schedules get
  one only when it is marked for them (`Background` of `tools.InternalTool`); the others are for the conversation. A
  tool an agent's list names must carry the mark: a test holds every shipped skill to it (SM-20).
- **An agent whose `tools` list names a tool it does not get** (not marked, switched off, its server not reached, a
  wrong name) runs without it, and Mira logs a warning at the run's start with the agent, the tools, the run's skill
  and the skills it uses (added 2026-12-30, SM-21).
- **The skill's agents** (`metadata.mira.agents`) get the tools their `tools` list names, whether the conversation,
  a thread or Home Assistant calls them (agents.md, Factory). Such an agent with `conversation: true` is a tool of
  the conversation once the skill is opened:

  ```yaml
  # skills/paperless/SKILL.md
  metadata:
    mira:
      mcp: { …, conversation: false, tools: [query_documents, get_document_content] }
      agents:
        paperless.recherche:
          description: Durchsucht die Dokumente mit einem Ziel und antwortet mit dem Ergebnis und den Quellen.
          context: background
          tools: [paperless__query_documents, paperless__get_document_content]
          rights: [read_house, web]    # web: its tools return third-party text (web_content)
          conversation: true
          instructions: …
  ```
- **The price on a local model:** tools stand at the front of the prompt; when they come in mid-conversation, the
  prompt cache no longer fits and the next turn computes the prompt anew (on LM Studio up to about 48 s cold). Only
  conversations that use the skill pay it; on a cloud model it does not matter. Accepted.

## Connection and problems

- Mira connects to a skill's server when it starts, as to the servers under `mcp_servers`, and again when the
  connection drops.
- A server that cannot be reached does not stop Mira, nor the skill: the skill is there, its tools are missing until
  the server answers, and Home Assistant shows it under Repairs.
- A tool the skill names that the server does not have is a problem of the skill; the others are offered.
- A skill's `mcp` section with a mistake (no url, an unknown transport) is a problem of the skill: it does not start.

## Safety

- `web_content: true` makes what the server returns third-party text, as for any MCP server: after it, Mira asks
  before keeping or passing anything on, and critical actions are locked.
- `read_only` decides, as for any MCP server, whether background work may use the tools at all.
- **Third-party text before a call** (decision 8): the call's `_meta` says it (`io.mira-assist/third_party_text`), so
  the server can judge the call with it.
- **`read_only_tools`** (decision 7) names the server's tools that only read, for a server that reads and writes and
  does not mark its tools itself: those count as read-only, the others do not. `read_only: true`
  still makes all of them read-only. A name the server does not have changes nothing.
- **Mira's own code** may use a skill's server too, over the same connection, for fixed steps without a model: the
  inbox reads a document and marks it read through the skill paperless's server ([Inbox](inbox.md), decision 23). It
  calls the server's tools by their own names (`CallServer` of the MCP host), also ones the skill's `tools` list does
  not name; that list stays what the model and the skill's agents get.
- The rights of agents apply as for every tool (agents.md, Rights).

## Decided

1. A skill brings its MCP server in its `mcp` section; everything is in one place (variant 2).
2. Its tools are there from opening the skill until the conversation's session expires (2A).
3. The prompt cache miss on a local model when the tools come in is accepted (3A).
4. The skill's schedules get its tools.
5. The skill's `tools` list is the control; a read-only token is not required.
6. The skill's agents get its tools (those their `tools` list names); with `conversation: false` the conversation
   does not, only the skill's agents and schedules.
7. **Read-only per tool** (2026-11-24, the maintainer, 3C): `read_only_tools`
   in the `mcp` section, also in an entry under `mcp_servers`. Built as step 3 (SM-15).
8. **The server learns whether third-party text came before** (2026-11-24, the maintainer, A; step 4, built):
   a tool call of a turn carries `io.mira-assist/third_party_text` in its `_meta`, `true` when the turn read
   third-party text before the call (a web page, a mail, a tool marked `web_content`), else `false`. Every MCP server
   gets it, a skill's and one under `mcp_servers`; a server that does not know the key ignores it (MCP's `_meta`).
   Calls of Mira's own code without a turn (`CallServer`, the inbox) carry none. So a server can be stricter with
   what it does after third-party text (judge it, refuse it, ask), on top of Mira's own lock. Cost: one field per
   call.
9. **`skill_open` names why it cannot open a skill** (2026-12-10, the maintainer, B; step 5): a target skill without
   tools of its own points to `thread_start`, any other name is no skill (SM-18, SM-19).
10. **What an agent's list names, it gets** (2026-12-30, the maintainer; step 6): `hook_reference`, `hook_try` (skill
    `regel`) and `rezept` (skill `kochen`) lacked the mark `Background`, so `regel.schreiben` and `kochen.rezept` were
    offered no tool; a model that keeps to the offered tools could not write a rule (issue #30). They are marked, a
    test checks every shipped skill, and a missing tool leaves a log line (SM-20, SM-21).
