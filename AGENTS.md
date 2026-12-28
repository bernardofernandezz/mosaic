# Instructions for coding agents

**Read [CLAUDE.md](CLAUDE.md) completely before you change anything.** It is the only instruction file of this
repository, and it applies to every coding agent, whatever its name.

The rule that must hold even if you read nothing else: this machine runs other people's agents. Only signal,
suspend or end a process that you started yourself, identified by its PID and start time, never by its name.
