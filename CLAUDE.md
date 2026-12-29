# Claude Code

## Specs

The coding specs live in `doc/ai/spec/`. Before the first edit, read the ones
for the work at hand.

Any Go code:

- `conventions/` - style, constants, constructors, imports, interfaces; the
  README indexes the leaves
- `naming/` - banned identifier segments and their replacements, type and
  field names; `preposition/` for a preposition in a name, the entry the
  preposition check cites
- `comments.md` - which comments to delete, move to a design doc, or keep
- `error-handling/` - the principle in the README, a leaf per boundary: mcp,
  rest, external-api, infrastructure
- `stdlib-wrappers.md` - the `errors.Panic` wrappers for filesystem, JSON and
  time calls
- `locator.md` - the fluent URL builder, for every URL
- `package-design.md` - one type with methods per package, and when to split
- `package-taxonomy.md` - package roles and dependency direction as a service
  tool grows

A service or daemon:

- `entrypoint.md` - `main`, the environment, the instrument and exits, for
  every `cmd/` program
- `service-tool/` - the long-running tool: Run, lifecycle wiring, routes; the
  daemon, external API clients, the web package
- `lifecycle.md` - the lifecycle manager for servers and workers
- `pillars.md` - reporter, logger, recovery and telemetry wiring
- `service-concern.md` - what a daemon asks of its operator, exported and
  served beside its metrics
- `database.md` - storage paths, the sqlite and postgres openers, sqlite as
  the default
- `http-client.md` - outbound HTTP: the stall_client builder, pool views, who
  owns and closes a client
- `model-context.md` - MCP tools from a `<path>/model_context/` subpackage
- `multi-instance.md` - several backends of one type on `pkg/inventory`
- `generated-api.md` - REST through oapi-codegen, and the daemon's one client

A command-line tool:

- `check-tool.md` - fetch, filter, format, print
- `entity-wrapper.md` - wrapping an external system's entity for rendering
- `console-status.md` - how entities render on the command line

Tests and examples:

- `testing/` - doubles, served surfaces, outage tables
- `test-placement.md` - the unit/ and integration/ homes, the process
  boundary, black-box tests
- `fixture.md` - the `fixture/` directory and its helpers
- `example.md` - `<path>/example/` and `cmd/example/`

Build and CI:

- `build.md` - gobuild cross-compilation and the build information stamp
- `taskfile.md` - the task runner, git hooks, the pipeline

## Commands

- `task lint` - golangci-lint, then gocheck, applying its fixes;
  `task lint-check` reports without writing
- `task test` - the suite, with the `local` build tag

## Layout

- `strata/container/` - one Containerfile directory per image
- `strata/plugin/soil/skills/` - skills other repositories invoke as
  `/soil:<name>`; general-purpose only, a skill tied to one consumer's
  infrastructure stays in that consumer
- `graft/` - code in languages other than Go, one directory per language
- `doc/ai/runbook/` - the runbooks behind the plugin skills
