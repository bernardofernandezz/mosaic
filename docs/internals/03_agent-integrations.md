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

**The daemon knows moved provider data as it was when it started.** Providers let users move their data with variables
such as `CLAUDE_CONFIG_DIR`. `daemon start` [passes them on](01_architecture.md#the-daemon-process), but a daemon that
runs does not see a later change. `storage status` therefore measures in the process of the command.

## What the providers offer

What Claude Code, OpenAI Codex and OpenCode offer to a program that watches them. The facts come from the
documentation at the end of this page. What we measured ourselves is marked **measured**. All of it was checked in
December 2026.

| | Claude Code | OpenAI Codex | OpenCode |
| --- | --- | --- | --- |
| Process | native `claude`. Background sessions run below a supervisor | native `codex`. The npm launcher is a Node parent on Windows and replaces itself on Linux (**measured**, Node 24). Can use a background server | native `opencode`. Version 2 adds a background server, `opencode serve --service` (**measured**) |
| Events | command hooks: `SessionStart`, `Stop`, `Notification`, `SessionEnd`, … | the same hook model, and App Server notifications | V2 plugin event stream |
| Turn state | `Stop`, `idle_prompt`, or `claude agents --json` | `thread/status/changed` with `activeFlags` | `session.status`, `session.execution.*`, or `GET /api/session/active` |
| Resume | `claude --resume <id>` | `thread/resume` | server-side sessions |
| Asking for a stored session | background sessions only: `claude agents --json --all` | `thread/read`, without loading it | `GET /api/session/{sessionID}` |
| Native unload | background sessions only: `claude stop`. The supervisor can also end a finished one that nobody opened for an hour | a thread unloads 60 s after its last subscriber left | not found |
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
- On Linux the desktop app of OpenCode is `/usr/bin/opencode`. Nothing in the process table tells it from the command
  line, so it is reported as an agent.

[ADR 0009](../adr/0009-discovery-by-program-name.md) has the rule that follows from this.

### Tests with the real programs

**Measured** on 2026-12-29, on WSL2 and Windows 11. Every program had an empty home and no account, and got no prompt.
The process lists and numbers of MOSAIC were compared with `/proc` and `Win32_Process`.

| Program | Ran on both systems | Child processes |
| --- | --- | --- |
| Codex 0.180.0 (npm) | sign-in screen, `app-server`, `sandbox` | the command in `codex sandbox`, and `git` |
| OpenCode 1.19.6 (npm) | terminal interface, `serve` | a shell command, without a model |
| OpenCode 2.7.0 (GitHub) | terminal interface, `serve` | its background server. A shell command on WSL2 only |
| Claude Code 2.1.358 (npm) | first start screen | none without an account |

- Each start was one agent of the right kind. On Windows the Node launcher of Codex and `codex.exe` were one agent.
- Helpers were grouped and never reported as agents: `bwrap`, `codex-linux-sandbox`, `opencode-pty`, `git`, `conhost`.
- `codex sandbox` left nothing behind when its first process was killed. OpenCode 1 left the running shell command, and
  it was listed as a leftover on both systems.
- `codex app-server daemon start` (WSL2) leaves two processes, the server and its updater. They are two agents.
- The background server of OpenCode 2 outlives the window that started it and serves the other ones. It then continues
  as a new run, whose parent is the run that ended.
- Both lines of OpenCode keep their data in `$XDG_DATA_HOME/opencode` if that variable is set, on Windows too.

### Sessions and activity

This is the ground for v0.0.2.

- **A stopped turn is not an idle session.** The `Stop` payload of Claude Code includes `background_tasks` and
  `session_crons`, so a consumer can tell "done" from "waiting to be woken". The one of Codex says nothing about
  background work.
- **Not every turn ends with `Stop`.** In Claude Code an interrupted turn fires `Interrupt`, and an API error fires
  `StopFailure`. A consumer that knows only `Stop` believes that these agents still work.
- **A hook payload is private.** It has the last answer of the model, and other events have the prompt or the command.
- **`claude agents --json` needs no hook.** Claude Code calls it the supported way to read its state from outside. It
  prints the PID, the session ID, `busy`, `waiting` or `idle`, and what a waiting session waits for. Each call starts a
  program: 142 ms, 77 ms of CPU and 108 MiB (**measured**, 2.1.358 on WSL2, median of five).
- **The provider can install a hook.** Claude Code, Codex and OpenCode 2 each have a command that adds and removes a
  plugin, also from a GitHub repository. So no file of a provider has to be edited.
- `SessionStart` of Claude Code accepts only `command` and `mcp_tool` hooks. An integration over HTTP alone would
  miss it.
- Codex runs a hook only after the user reviewed and trusted it. A changed hook has to be reviewed again.
- Resuming can cost money. A resumed Claude Code session reports `context_tokens`, `prompt_cache_likely_expired` and
  `estimated_cache_write_usd`.
- Background commands and subagents that were running do not survive a resume. Only a background session that its
  supervisor restarts takes them along.
- OpenCode V1 plugins do not run in V2. npm serves 1.19.6 as `latest`, the latest release on GitHub is 2.7.0, and both
  lines are in use.
- Node on Windows connects to named pipes only. A TypeScript plugin could not reach a daemon on `AF_UNIX`.

### Work outside of the window

All three can run an agent in a process that is no child of the window on the screen. What is started in it does not
belong to the window, so a limit on the window does not reach it. This matters from v0.0.3 on.

| | What is shared | How to do without it |
| --- | --- | --- |
| Claude Code | A supervisor runs the background sessions, each in a process of its own. It starts with the first of them | Only by switching background sessions off: `CLAUDE_CODE_DISABLE_AGENT_VIEW` |
| Codex | One background server for the windows of a user | `codex --no-daemon` |
| OpenCode 2 | One background server for the windows of a user | `opencode --standalone` |

Where these processes end up when the first window was started inside limits is not measured yet.

## Sources

- Claude Code: [hooks](https://code.claude.com/docs/en/hooks), [sessions](https://code.claude.com/docs/en/sessions),
  [background sessions](https://code.claude.com/docs/en/agent-view),
  [plugins](https://code.claude.com/docs/en/discover-plugins)
- Codex: [App Server](https://developers.openai.com/codex/app-server),
  [hooks](https://developers.openai.com/codex/hooks), [plugins](https://developers.openai.com/codex/plugins/build),
  [command line](https://developers.openai.com/codex/cli/reference)
- OpenCode: the documentation in its [repository](https://github.com/anomalyco/opencode),
  [command line](https://opencode.ai/docs/cli), [server](https://opencode.ai/docs/server),
  [plugins](https://opencode.ai/docs/plugins)
- Node: [paths for local connections](https://nodejs.org/api/net.html#identifying-paths-for-ipc-connections)
