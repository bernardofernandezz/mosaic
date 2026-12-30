# Development

You need [Go](https://go.dev/dl/) 1.26 or newer and Git. No Node, no root, and a C compiler only for the race
detector.

```sh
git clone https://github.com/bernardofernandezz/mosaic
cd mosaic
go build ./cmd/mosaic
go test ./...
```

`make` lists the tasks. It needs Linux or WSL2. On Windows, use the `go` commands directly.

| Task | Command |
| --- | --- |
| What CI checks | `make check`, or `make -j check` to run it side by side |
| Tests with the race detector | `make test` |
| One test | `go test -run TestOrphans ./internal/agent` |
| Format and sort imports | `make fmt` |
| Conventions and package boundaries for both systems, and the workflows | `make lint` |
| Known vulnerabilities | `make vulnerabilities` |
| Windows tests from WSL2, run natively on the host | `make test-windows` |

The first `make lint` compiles the linter, which takes a few minutes. CI uses the same tasks with the same pinned
versions.

## CI

[ci.yml](../../.github/workflows/ci.yml) runs for every pull request and every commit on `main`:

| Job | What it proves |
| --- | --- |
| Lint | Format, conventions, package boundaries, workflows, and no known vulnerabilities |
| Test | The tests pass natively on Linux and Windows, each on x86-64 and ARM64. With the race detector, except on Windows ARM64, where Go has none |
| Package | The files of a release can be built. They stay with the run for 7 days, as the artifact `dist` |
| Install | The install scripts install these files on each system and processor, and the programs start there |
| Website | The website builds, and no document links to a page that does not exist |
| Check | All of the above passed. Branch protection needs only this one |

A [release](release.md) runs the same jobs and publishes what Package built.

What else looks at the repository:

- **CodeRabbit** reviews pull requests with the rules in [.coderabbit.yaml](../../.coderabbit.yaml). If it does not start
  by itself, comment `@coderabbitai review`. It advises, and `Check` decides. `main` takes only pull requests without
  open review threads.
- **CodeQL** and **secret scanning** are set up in the repository settings, not in a file.
- **Dependabot** updates Go modules, actions and the packages of the website once a week. The tools pinned in the
  Makefile are updated by hand.

## Try a build

Give it a state directory of its own, so that it never touches your recorded data:

```sh
export MOSAIC_HOME=$(mktemp -d)
go run ./cmd/mosaic daemon run       # in the foreground, with the log on the terminal
```

Use the other commands in a second terminal with the same `MOSAIC_HOME`. On Linux you can also ask the daemon
directly:

```sh
curl --unix-socket "$MOSAIC_HOME/daemon.sock" http://mosaic/v1/status
```

If you work with a coding agent, that agent is in the results. That is correct.

Where a new test belongs, and what makes one unreliable here, is in [Testing](../internals/10_testing.md).

## Website

`site` is the landing page and these documents as a website. It is the only part that needs Node and
[Bun](https://bun.sh). `make check` does not cover it, CI does.

```sh
cd site
bun install
bun run dev      # http://localhost:3001
bun run build    # plain files in site/apps/web/out, for any static host
```

The site has no text of its own under `/docs`. It reads the Markdown files in `docs`, and three from outside: the part of
`README.md` from "Install" up to "Documentation", `SECURITY.md`, and `benchmarks/README.md`. A link to any other file
leads to GitHub. A link to a page that does not exist fails the build. The menu and the list of files are in
`site/apps/web/src/lib/source.ts`.

The map at `/roadmap`, and its short form on the landing page, are drawn from the [roadmap](../roadmap.md). To change
them, change that document. `site/apps/web/src/lib/roadmap.ts` reads it, and fails the build if a version has another
form than this:

- A row in the table, with `Released` and the date, `Next` or `Planned` as its state.
- `## v0.0.3: start inside limits`, and one paragraph that says what the version is for.
- `###` and the name of a topic, with a list in which every item is `- [ ] **Name.** What it does.`
- `### Exit criteria`, with a list of `- [ ] What is proven.`
- `### Open questions`, if there are any, with a list of `- **Question?** What is known.`

What comes later is a list below `## Later, not planned`.

[pages.yml](../../.github/workflows/pages.yml) publishes it at <https://bernardofernandezz.github.io/mosaic/> when one of
these files changes on `main`. It sets two variables, which another host needs as well:

- `SITE_URL` is the public address without a path, such as `https://bernardofernandezz.github.io`. Without it, link
  previews in chats and on social media point to `localhost` and show no picture.
- `NEXT_PUBLIC_BASE_PATH` is the path, here `/mosaic`. At the root of a host it is not needed. A link in the site needs
  the `Link` of Next.js, which adds the path. A plain `a` element does not, and breaks there.

## Recipes

**Add an integration.** If a list of program names is enough, add one entry to `BuiltIn` in
`internal/agent/integration.go` and a line to its test. Verify the name on a running agent, on both systems if you
can, and link the provider's documentation in [Agent integrations](../internals/03_agent-integrations.md). A branch on
the provider's name does not belong anywhere else.

**Add a command.** Give it a file in `internal/cli`, add it to `root` in `cli.go`, and list it in
[Commands](../user/cli.md). A test fails until it is listed.

**Add a capability.** Add it to `capability_linux.go` and `capability_windows.go` in `internal/platform`, with a probe
and a sentence that says what the operation does. Then list it in [Platforms](../user/platforms.md#capabilities).

**Change the database.** Add a migration at the end of the list in `internal/storage/schema.go`.
[Persistence](../internals/07_persistence.md#changing-the-schema) says what it must not do.
