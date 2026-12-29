# Agent integrations

An integration is data: a name, the names of its programs, and the directories of its provider. Adding one needs no
code, and users can add their own in the [configuration](../user/configuration.md#your-own-agents). The steps for a
built-in one are in [Development](../operations/development.md#recipes).

What MOSAIC may do with an agent depends on its [level](04_workload-lifecycle.md#level-of-a-run). In v0.0.1 every
agent is `observable`: found, measured, never modified.

## Rules for every integration

1. It **declares** its features: `discovery`, `usage`, `storage`, `session`, `activity`, `checkpoint`, `resume`. The
   last four are false for every integration in v0.0.1. Core code reads the declaration and never tests the
   provider's name.
2. Only documented provider interfaces are used. Transcripts and session files are never parsed.
3. Provider events are untrusted input. An unknown or malformed event is logged and dropped.
4. An idle signal is information, not permission to stop anything.
5. If the provider did not confirm an action, the action failed.

A feature that is declared and does not work is a bug. One that is missing is a limit, and the declaration is how
the rest of MOSAIC learns about it.

**Only the command line knows where moved provider data is.** Providers let users move their data with variables such
as `CLAUDE_CONFIG_DIR`, and a daemon that systemd started [does not see them](01_architecture.md#the-daemon-process).
`storage status` therefore measures in the process of the command. In the daemon, and in the integrations that
`GET /v1/capabilities` returns, the directory can be the default although the data is somewhere else. Nothing in the
daemon may rely on it before that is solved.

## What the providers offer

What Claude Code, OpenAI Codex and OpenCode offer to a program that watches them. The facts come from the
documentation at the end of this page. What we measured ourselves is marked **measured**. All of it was checked in
December 2026.

| | Claude Code | OpenAI Codex | OpenCode |
| --- | --- | --- | --- |
| Process | native `claude` | native `codex`. The npm launcher is a Node parent on Windows | native `opencode` |
| Events | command hooks: `SessionStart`, `Stop`, `Notification`, `SessionEnd`, … | the same hook model, and App Server notifications | V2 plugin event stream |
| Turn state | `Stop`, `idle_prompt` | `thread/status/changed` with `activeFlags` | `session.status`, `session.execution.*` |
| Resume | `claude --resume <id>` | `thread/resume` | server-side sessions |
| Native unload | none | a thread unloads 60 s after its last subscriber left | not found |
| Storage format | documented as internal and unstable | JSONL, undocumented schema | internal |

### Recognising an agent

**Measured**: every simple way to find an agent invents some.

- The real path of Claude Code is `…/claude/versions/2.1.358`. Its base name is a version number.
- Claude Code runs its bundled `rg`, `grep` and `find` *as the same executable* with another `argv[0]`. Matching the
  executable path reports every search as a new agent.
- Supervisors leave shells whose arguments contain the word `claude`. Matching the command line reports those too.
- Some programs write their whole command line into `argv[0]`. An MCP server started by `npx` shows up as
  `npm exec server --key=…`, so taking `argv[0]` as a name can show and store a secret.
- On Windows the Claude desktop app is also called `claude.exe`. The desktop app is a GUI program and the three
  command lines are console programs, which the PE header tells.

[ADR 0009](../adr/0009-discovery-by-program-name.md) has the rule that follows from this.

### Sessions and activity

This is the ground for v0.1.0.

- **A stopped turn is not an idle session.** The `Stop` payload of Claude Code includes `background_tasks` and
  `session_crons`, so a consumer can tell "done" from "waiting to be woken".
- `SessionStart` of Claude Code accepts only `command` and `mcp_tool` hooks. An integration over HTTP alone would
  miss it.
- Codex runs a hook only after the user reviewed and trusted it.
- Resuming can cost money. A resumed Claude Code session reports `context_tokens`, `prompt_cache_likely_expired` and
  `estimated_cache_write_usd`.
- Background commands and subagents that were running do not survive a resume.
- OpenCode V1 plugins do not run in V2. npm serves 1.19.6 as `latest`, the latest release on GitHub is 2.6.7, and both
  lines are in use.
- Node on Windows connects to named pipes only. A TypeScript plugin could not reach a daemon on `AF_UNIX`.

## Sources

- Claude Code: [hooks](https://code.claude.com/docs/en/hooks), [sessions](https://code.claude.com/docs/en/sessions)
- Codex: [App Server](https://developers.openai.com/codex/app-server),
  [hooks](https://developers.openai.com/codex/hooks)
- OpenCode: the documentation in its [repository](https://github.com/anomalyco/opencode)
- Node: [paths for local connections](https://nodejs.org/api/net.html#identifying-paths-for-ipc-connections)
