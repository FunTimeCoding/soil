# Check Tool Spec

A check tool fetches entities from a system, filters them, and prints them for
a person - or as JSON for the monitor. Read this before writing a
new check or adding an entity to an existing one. `pkg/github/check/job/` is a
complete example to copy from.

## The check package

A check lives in `pkg/<domain>/check/<entity>/` with four parts: `check.go`,
a private `collect.go`, `print_notation.go`, and an option package. `main`
registers the flags, fills the option, builds the clients and calls `Check`;
the check itself never builds a client, so a test can hand it a mock
(`entrypoint.md`).

The option is a plain struct named after the entity, such as `option.Job`, with
a `New()` and no other methods. It holds the flag values and nothing else.

`Check` runs in a fixed order, as in `pkg/github/check/job/check.go`:

```go
func Check(
	o *option.Job,
	c face.GitHubClient,
) {
	elements := collect(c, o)

	if o.Notation {
		printNotation(elements, o)

		return
	}

	owner := c.MustUser().Name

	if o.Verbose {
		console.Format("Owner: %s\n", owner)
	}

	f := constant.Format.Copy().Tag(consoleConstant.TagTimestamp)

	for _, e := range elements {
		console.Line(e.Format(f))
	}

	if len(elements) == 0 {
		monitor.NoRelevant(monitorConstant.GoGitHubJob.Plural)
	}
}
```

The format is copied before it is changed, because `constant.Format` is shared
by every caller in the domain (`console-status.md`).

## Flags

Most checks register the same flags, named by constants in
`pkg/argument/constant`. Domain-specific flags such as `--critical` go on the
same argument instance.

| Flag | Effect |
|------|--------|
| `--notation` | JSON for the monitor instead of lines |
| `--all` | include what the filter would drop |
| `--copyable` | a plain URL instead of a clickable link (`TagCopyable`) |
| `--extended` | detail lines under each entity (`Extended()`) |
| `--verbose` | extra context, such as the account being checked |

## Notation

Every check supports `--notation`, which is how the monitor reads it.
`printNotation` builds a `report.New()`, caps the entities with `report.Trim`
unless `--all` is set, adds one `AddItem` per entity - its collector, its
`MonitorIdentifier`, a severity, a detail line, a link and its update time -
and prints the report (`pkg/github/check/job/print_notation.go`). The severity,
`soil.Critical` or `soil.Information`, is the domain's judgment. Each check
registers its collector in `pkg/monitor/constant/collector.go` with
`collector.New`: the command that runs it, a short prefix, the plural that
`NoRelevant` prints, the interval and the source, as `GoGitHubJob` passes
`"goforge github job"`, `"ghjob"`, `"GitHub jobs"`, five minutes and
`DefaultSource`.

## Multi-entity domains

When a domain has several entity types worth checking, it gets one command
with a subcommand per entity rather than one command per entity
(`entrypoint.md`, Flat flags or subcommands). Each entity keeps its own check
package beside the others, with its own option struct, and shares the domain's
client, constants and format preset.

Each subcommand binds its flags straight onto its entity's option, registers
its own `--notation`, and calls `Check`. Its collector's command is the tool
and the verb, such as `"gobserve alert"`; gomonitor splits that on spaces and
appends `--notation` when it runs the check.

The system's name joins the path when the entity noun alone doesn't say which
system it means: `goforge github job` beside `goforge gitlab job`. A tool can
mix both depths - `gobserve alert` sits beside `gobserve sentry issue`.
