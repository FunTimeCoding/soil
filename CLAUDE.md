# Claude Code

## Specs

Design and coding specs live in `doc/ai/spec/`:

- `doc/ai/spec/conventions/` - coding style (README index; leaves: style,
  formatting, files, constants, constructors, imports, interfaces)
- `comments.md` - when a comment earns its place: what to delete, graduate,
  refactor away, or keep
- `naming.md` - banned identifier segments, replacement patterns, type/field
  naming rules
- `entrypoint.md` - main, Main(), sentry setup (shared by all cmd/ programs)
- `service-tool/` - long-running service tool pattern (Run, lifecycle wiring,
  routes; the daemon, clients, the web package)
- `check-tool.md` - CLI check tool pattern (fetch, filter, format, print)
- `lifecycle.md` - lifecycle manager for servers and workers
- `entity-wrapper.md` - entity wrapper pattern
- `console-status.md` - fluent status line builder
- `database.md` - service persistence (storage paths, sqlite/postgres openers,
  lite-as-default selection)
- `http-client.md` - outbound HTTP (stall_client builder, pool views, who
  owns and closes a client, the named exceptions)
- `testing/` - integration testing patterns (mocks, served surfaces, outages,
  store)
- `test-placement.md` - where test files live (unit/ and integration/ homes,
  the process-boundary line, black-box rule)
- `build.md` - gobuild cross-compilation and the build information stamp
- `taskfile.md` - task runner, git hooks, CI pipeline
- `locator.md` - fluent URL builder (`pkg/web/locator`)
- `generated-api.md` - OpenAPI codegen pattern (generated/, client/, server/
  structure)
- `doc/ai/spec/error-handling/` - error handling strategies (README for
  principle + strategy, leaves: mcp, rest, external-api, infrastructure)
- `pillars.md` - unified service wiring: reporter, logger, recovery, telemetry
- `stdlib-wrappers.md` - PanicOnError wrappers for filesystem, JSON, and time
  stdlib calls
- `example.md` - example code conventions (pkg/<domain>/example/, cmd/example/)
- `fixture.md` - test fixture patterns (fixture/ at repo root, helpers,
  constants)
- `model-context.md` - MCP tool exposure pattern (model_context/ subpackage,
  HTTP transport)
- `multi-instance.md` - multi-backend services on the shared `pkg/inventory`
  (instance type, resolution, pools, sessions)
- `package-design.md` - one struct with receivers per package rule (when to
  extract sub-packages)
- `package-taxonomy.md` - package roles, dependency direction, and promotion
  criteria for growing service tools

Read the relevant spec before working in that area.

## Design Docs

How one system works, its decisions and how it is checked, live in
`doc/ai/design/`:

- `salt-parser.md` - salt state parser (`pkg/salt`): Jinja lexer and parser,
  the state reader with guards, requisite and top matching, guard evaluation
  per minion, the gosalt reports, testing against real salt
- `sign-on.md` - OpenID Connect sign-in for daemon pages
  (`pkg/web/authorization/client`): the flow, the cookies, the signed-in user
  and the hook, what it leaves to the provider, configuration, testing
  against gogated and an Entra fake
- `gogated.md` - soil's authorization server (`pkg/tool/gogated`): protocol
  routes, sign-in sources and sessions, the ID token's claims, refresh and
  revocation, clients, administration, configuration, testing

Read the system's design doc before working on it.

## Project Structure

- `cmd/` - service entry points
- `pkg/` - library and service packages
- `doc/ai/spec/` - design and coding specs
- `doc/ai/design/` - design docs, one per system
- `.claude-plugin/` - Claude Code plugin manifest and marketplace catalog
- `strata/plugin/soil/skills/` - plugin skills, invoked as `/soil:<name>` from
  consuming repositories
- `strata/container/` - Containerfiles, one directory per image
- `graft/` - code in languages other than Go, one directory per language
- `doc/ai/runbook/` - operational runbooks backing the skills
- `doc/ai/seed/` - seeds for work in progress across sessions (daemon
  ownership: the open work)

## Claude Code plugin

This repository is a Claude Code plugin named `soil` and its own
marketplace. General-purpose skills (session lifecycle, lint, commit
messages) live here; skills specific to a consumer's infrastructure
stay in that consumer's repository. Skills reference runbooks via
`${CLAUDE_PLUGIN_ROOT}` so paths resolve from any consuming repository.

- `/plugin marketplace add <path-or-url-to-this-repo>` registers it
- `/plugin install soil@soil` installs the plugin
- `/reload-plugins` picks up local edits during development
