# 0009. Discovery by program name

Accepted, 2026-12-28.

## Context

Three obvious ways to recognise an agent were tested against live processes:

| Match on | Result |
| --- | --- |
| Executable path | Fails. The file is `…/claude/versions/2.1.358`. Claude Code also runs its bundled `rg` as the same file, so every search looks like an agent |
| Anywhere in the command line | Fails. Shells that merely mention `claude` are reported |
| Program name | Works. `argv[0]` is `claude` for the agent and `rg` for the search |

On Windows the program name is the file name, and the Claude desktop app is also `claude.exe`. Its PE header
says GUI, and the headers of the Claude Code, Codex and OpenCode CLIs say console.

## Decision

Match the base name of `argv[0]`, or the kernel's short name, without `.exe`. For interpreters, use the
name of the script. On Windows, ignore GUI programs. Integrations are lists of program names, and users can
add their own.

Command lines are read for matching and then dropped. They can contain prompts and secrets, so they are
never stored, logged or returned by the API.

## Consequences

- A process can call itself anything. Discovery is a convenience, not an identity check, and nothing that
  changes a process may rely on it. [ADR 0003](0003-management-starts-at-launch.md) removes that need.
- Short commands such as `claude --version` appear as very short runs.
- An unrelated console program that happens to be called `codex` is reported as Codex.
