# Contributing

Bug reports, fixes and new integrations are welcome. For anything larger, open an issue first. The
[scope](docs/roadmap.md#scope) says what MOSAIC is meant to do, and a feature outside of it needs a decision before it
needs code.

A wrong number is a bug too. Report it with the output of `mosaic doctor`. Report security problems
[privately](SECURITY.md#reporting-a-vulnerability).

## Before you change something

1. Set up the project: [Development](docs/operations/00_development.md).
2. Read [AGENTS.md](AGENTS.md). It has the rules of this repository, for people and for coding agents.
3. Find your way around: [Architecture](docs/internals/01_architecture.md).

## Pull requests

- One topic. Say what changes for the user, and how you checked it.
- Behaviour, tests and documentation change together. A bug fix starts with the test that fails without it.
- `make check` passes. Linux and Windows matter equally. If you could test only one of them, say so.
- [Conventional Commits](https://www.conventionalcommits.org), with the package as scope:
  `fix(agent): keep orphans with their agent`.
- No co-author trailers for AI tools. The person who opens the pull request is responsible for the change.
- A change to a contract needs a [decision record](docs/adr/README.md). Contracts are package boundaries, capability
  semantics, `--json` keys, exit codes and the database schema.
- A new dependency needs a reason: what it does that the standard library or a few lines cannot.

Everybody who takes part follows the [Code of Conduct](CODE_OF_CONDUCT.md). Contributions are licensed under the [Apache License 2.0](LICENSE).
