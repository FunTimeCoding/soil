---
base: doc/ai/spec
---

# Entrypoint Spec

How every `cmd/` program is put together: what `main` does, how it reads the
environment, and how it exits. Read it before writing or changing a `main`.

## main

`cmd/<name>/main.go` is the only code that touches the process - arguments,
environment, exit. It builds the dependencies, calls the tool package, and
turns the result into the exit. It holds no logic, because nothing can import
`package main` to test it. A flat tool's `main`, from `cmd/gowait/main.go`:

```go
func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gowaitConstant.Identity)
			defer func() { s.Flush(recover()) }()
			a := argument.NewInstance(gowaitConstant.Identity)
			a.Instrument(s)
			a.String(argumentConstant.File, "", "File to wait for")
			a.Duration(argumentConstant.Timeout, 3*time.Minute, "")
			a.Parse()
			o := option.New()
			o.File = a.GetString(argumentConstant.File)
			o.Timeout = a.GetDuration(argumentConstant.Timeout)

			if e := wait.Run(x, o); e != nil {
				terminal.New(s).Exitf("%s\n", e)
			}
		},
	)
}
```

The tool package, `pkg/tool/<name>`, takes everything as parameters and reads
nothing from the process, so a test can call it directly. Its entry is
`New(...) *cobra.Command` for subcommands, `Run(x, option, instrument)` for a
daemon, and `Run(x, option)` for a flat tool. It returns an error - or a result,
for a check that found something - and exits only through the terminal `main`
gives it. Validating the option, such as one flag requiring another, is the
tool package's job too.

Built dependencies are parameters; the option struct holds configuration. A
function beyond the entry is named for what it does, such as a parse helper
for what it parses (`go:pkg/tool/goaudit.Roots`). When a domain package
already does the work, `main` calls it directly - `gogitstatus` calls
`status.Check`.

Nothing is linked in. The version stamp is Go's own build information, read by
`stamp.New()` (`build.md`).

## Environment, home and paths

`main` reads defaults and optional values from the environment and passes them
in. Secrets go on the option at startup rather than being read per request. A
value without which a feature would silently disappear is required, so its
absence fails loudly. Two reads stay inside packages: a client's own
`NewEnvironment`, and `t.Required` for a token only one command needs.

A file another program keeps under home, such as `known_hosts`, gets its path
from a library function of home built on `go:pkg/system.HomePath`, as
`go:pkg/system/secure_shell.KnownHostsPath` does. Home is read once, in
`NewEnvironment` or in `main`.

`main` makes path arguments absolute with `go:pkg/system.ResolvePath`.
Libraries take absolute paths and refuse relative ones, as
`go:pkg/git.RevisionFiles` does, rather than calling `filepath.Abs` and
resolving against wherever the process happens to run.

## Flat flags or subcommands

Daemons and single-purpose tools use flat flags through `argument.NewInstance`;
a daemon takes a config path and at most `--port` (`service-tool/`). Tools with
several operations use cobra subcommands, and most of them are a daemon's
command-line client. From `cmd/gopostgres/main.go`:

```go
func main() {
	interrupt.Run(
		func(x context.Context) {
			s := instrument.NewCommandLine(x, gopostgresConstant.Identity)
			defer func() { s.Flush(recover()) }()
			t := terminal.New(s)
			c := client.NewEnvironment(stall_client.WithLong())
			defer c.Close()
			o := gopostgres.New(c, t)
			argument.CobraInstrument(o, s)
			argument.CobraStamp(o, gopostgresConstant.Identity)
			argument.CobraExecute(x, o)
		},
	)
}
```

Each subcommand has its own file and receives the command context, which
carries the client's face, the terminal and the persistent flags such as
`--instance` (`multi-instance.md`); a subcommand binds its own flags to local
variables (`pkg/tool/gopostgres/`).

A process has one root context, and `main` starts by taking it:
`go:pkg/interrupt.Run` hands a command-line tool's body the root
`go:pkg/interrupt.Context` makes, and `go:pkg/interrupt.RunDaemon` a daemon's
(`lifecycle.md`). For a command-line tool the first
Ctrl-C or SIGTERM cancels it, and a process still running two seconds later -
or after a second signal - exits 130. Production code makes no root of its own:
goanalyze's `root_context` refuses `context.Background` and `context.TODO`
everywhere but the one call marked `// goanalyze:ignore root_context`, in
`pkg/interrupt`. `argument.CobraExecute` runs the commands
under it, so a subcommand passes `o.Context()` to its client rather than
making its own; a flat-flag tool's `main` takes the root itself and hands it to
`Run`. A started write therefore finishes on Ctrl-C (`error-handling/
infrastructure.md`) and a read stops. The cancellation that comes back ends
the process quietly: the terminal's and `system.Exitf`'s exits print nothing
for an error `errors.Interrupted` matches and exit 130, and telemetry records
the command as `interrupted`
(`TestInterruptedExitlnEndsQuietlyAsInterrupted`).

A tool fronting several systems has one level per system, named like its MCP
tool prefixes: `goatlassian jira search-issues` beside the `jira_search` tool.
Check tools take a level per entity noun the same way (`check-tool.md`). Such
a tool gets one client factory per system on a `Clients` value
(`go:pkg/tool/gobserve.Clients`), so each command needs only its own system's
environment. A check receives its clients as parameters.

## Client constructors

A client package offers `NewEnvironment()` for a dependency the program needs,
where a missing variable panics at startup, and `NewOptional()` for one it can
do without, which returns nil so the caller skips the whole feature. When the
consumers hold an interface, `NewOptional` returns the interface, so a nil
stays nil. A package that can't know all its consumers offers `NewOptional`,
keyed on the variable that has no sensible default, such as goclauded's token.

A binary started by something whose environment we don't control uses
`NewOptional` - `gobuild` and `gomodule` on GitHub runners, `goffrelay` started
by the browser; a command-line tool's instrument comes from
`go:pkg/instrument.NewOptionalCommandLine` then. Those environments are nearly
empty, and a required read there exits before doing anything, with an error
nobody sees. Where we set the environment ourselves - hooks, launchd plists, our
CI - the binary keeps `NewEnvironment`, and the variable goes where that invoker
reads it from.

A daemon reads its required variables only in the serve path, so its import and
install modes run without them.

## The instrument

Inside the root, `main` starts the instrument from it - `instrument.New(x, …)`
for a daemon, `instrument.NewCommandLine(x, …)` for a command-line tool - and
defers its flush, as both examples above do. It holds the reporter, the recorder
and the logger. A daemon's `Run` takes it as `face.Instrument` and pulls all
three from it; a flat tool hands it to `a.Instrument(s)` before parsing; a cobra
tool to `argument.CobraInstrument`. Logger and recovery wiring is in
`pillars.md`.

A binary whose environment we don't control records no telemetry and starts
`reporter.NewOptional(...)` with `RecoverFlush` instead (`cmd/gobuild/main.go`).

## Exits

| Exit | Meaning |
|------|---------|
| 0 | success |
| 1 | any failure |
| 2 | usage error from flag parsing |
| 130 | interrupted - a cancellation the root caused, never reported |

The kind of failure travels in the response body, not the exit code
(`error-handling/README.md`, Answering an error).

The reporter is for unexpected panics. A parse error, a check with findings and
a daemon's error answer are expected, and exit without reporting. A
command-line client prints a failed response and exits 1, since the daemon has
already reported it if it needed reporting; between daemons, `refusal.New`
marks such a failure `reported` (`error-handling/external-api.md`).

A command-line tool exits through the `pkg/terminal` `Terminal` that `main`
builds, which records the outcome in telemetry before exiting - a plain
`os.Exit` records nothing. Results go to stdout and failures to stderr, so a
pipe receives only results.

A result - a list, a state, counts, an entity - prints as JSON. Extras a text
view showed beside a list, such as a header, totals or notes, become a summary
object beside it, a named condition becomes a typed field, and a `warnings`
list appears only where the answer is incomplete - a failure still exits as an
error rather than becoming a warning. A document - a transcript, a log, prose,
a file format - prints as itself through `t.Line`, with one notice line on
stderr when it is incomplete.

A typed response is checked before its `JSON200`
is read, with `t.Reject` when it is nil, and `t.Blockln` ends a command that
neither succeeded nor failed, such as a hook refusing a tool call.
