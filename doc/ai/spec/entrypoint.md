---
base: doc/ai/spec
---

# Entrypoint Spec

Shared conventions for all `cmd/` programs - `main`, reporter integration.

## main

`cmd/<name>/main.go` is the composition root. `main()` is the only code that
touches the process - `os.Args`, the environment, `os.Exit`, the instrument -
and it builds the real dependencies, hands them to `pkg/tool/<name>`, executes
and exits. It holds no logic, because nothing can import `package main` to test
it: option validation, the command tree and the operations live in the tool
package, which takes its dependencies as parameters - `New(dependencies)
*cobra.Command` for a subcommand CLI, `Run(option, instrument)` for a daemon,
and `Run` with what `main` parsed for a flat CLI. A parse helper keeps a name
for what it parses (`go:pkg/tool/goaudit.Roots`), and so does a second
operation.

When everything a tool does already lives in a domain package, `main` calls that
package directly - `gogitstatus` is `status.Check` - and `pkg/tool/<name>` holds
only the identity. A `Run` that only forwards is not written.

The tool package reads nothing from the process itself. What `main` read - the
working directory, a flag value - arrives as a parameter, so a parse turning raw
input into a valid option (`go:pkg/tool/goaudit.Roots`) is a function a test
calls with a temporary directory. The package returns an error, or for a check
that found something a result, and `main` turns either into the exit; package
code never calls a process exit itself, only through the terminal `main` handed
it.

That covers the home directory and configuration too. `main` reads a default or
optional value from the environment and hands it to `New` or the option - an
option `main` prefilled, as gobserve's log namespaces are - and a secret goes on
the option at startup, never read per request. A value whose absence would
silently drop a feature is required, not optional. Two reads stay in packages: a
client's `NewEnvironment` reading its own configuration, and `t.Required` for a
token one command alone needs.

A file an outside program keeps under the home directory - a kubeconfig,
`known_hosts`, a browser profile - keeps its location in the library, as a
function of home (`go:pkg/system/secure_shell.KnownHostsPath`). The library's
methods take the resulting path; the home read happens once, in `NewEnvironment`
or in `main`, never inside a method. The helper joins through
`go:pkg/system.HomePath`, which panics on an empty or relative home - an option
that never set its home is a wiring bug, and it fails where it happens instead
of writing under the working directory.

A path argument or path flag becomes absolute at the edge: `main`, or the
command `main` builds, joins it onto the working directory once with
`go:pkg/system.ResolvePath`, and libraries take absolute paths. A library never
calls `filepath.Abs` on its input; where a relative path would silently resolve
against the process, it refuses it instead, as `go:pkg/git.RevisionFiles` does.

Nothing is linked in. The version stamp is Go's own build information, read by
`stamp.New()` - see `build.md`.

There are two shapes depending on whether the tool uses flat flags or
subcommands.

### Choosing between flat flags and subcommands

**Flat flags** (`argument.NewInstance` + identity): daemons and
single-purpose tools. Daemons should always use flat flags - a
config path, maybe `--port`, nothing more. Whether a daemon takes
`--port` at all depends on its deployment target - see
`service-tool/`. Standalone tools that do one thing also use
flat flags.

**Subcommands** (cobra + identity): tools with multiple distinct
operations. Typically CLI clients that talk to a daemon (gopostgres,
gonetbox, gohabitica), but also standalone tools that grew past a
single verb.

A CLI fronting one system stays flat. One fronting more than one takes a level
per system, named like its MCP tools' prefixes, with its verbs unchanged inside
each level: `goatlassian jira search-issues` beside the `jira_search` tool,
`goatlassian confluence get-page` beside `confluence_get_page`. Check tools
follow the same idea for their entity nouns (`check-tool.md`, Multi-Entity
Domains).

Such a CLI takes a factory per system rather than the clients. `main` sets each
on a `Clients` value (`go:pkg/tool/gobserve.Clients`) and a command builds its
client when it runs, so a command needs only its own system's environment and a
test hands in mocks. A check takes the clients it reads as parameters -
`alert.Check(o, c, p)` - and never builds one itself.

### Flat-flag main (daemons, single-purpose tools)

```go
func main() {
    s := instrument.NewCommandLine(constant.Identity)
    defer func() { s.Flush(recover()) }()
    a := argument.NewInstance(constant.Identity)
    a.Instrument(s)
    a.String(argument.File, "", "File to wait for")
    a.String(argument.Process, "", "Process to wait for")
    a.String(argument.Locator, "", "Locator to wait for")
    a.String(argument.Contains, "", "String for locator")
    a.Duration(argument.Timeout, 3*time.Minute, "")
    a.Boolean(argument.Verbose, false, "Verbose output")
    a.Parse()
    o := option.New()
    o.File = a.GetString(argument.File)
    o.Process = a.GetString(argument.Process)
    o.Locator = a.GetString(argument.Locator)
    o.Contains = a.GetString(argument.Contains)
    o.Timeout = a.GetDuration(argument.Timeout)
    o.Verbose = a.GetBoolean(argument.Verbose)
    gowait.Run(o)
}
```

A daemon starts the same way with `instrument.New` and leaves out
`a.Instrument`; the instrument goes to `Run` instead.

`main` turns flags into the option and stops there. A check on what the
option holds - one flag requiring another, a value outside its set - is logic,
and lives in the tool package where a test reaches it.

`argument.NewInstance` takes the tool's identity, creates a scoped
flag set, and wires `--help` from the identity. `Parse()` registers
`--version`, parses, and exits cleanly on `--help` or `--version`. A flag
it does not know is a usage error, not a crash: the error and the usage go
to stderr and the tool exits 2, before any work and without a Sentry event.
`ParseSimple` answers the same way. `Parse` also
registers `--notation` unless the tool already has one; `--version --notation`
prints the stamp as JSON (`pkg/stamp/report`), the same shape the lifecycle
server's version route serves.
After parsing, populate the option struct using instance getters
(`a.GetString`, `a.GetBoolean`, `a.GetDuration`) or required
variants (`a.Required`, `a.RequiredInteger`).

Registration methods: `Boolean`, `String`, `Integer`, `Duration`,
`BooleanVariable`, `StringVariable`, `IntegerVariable`,
`StringSliceVariable`, `BooleanShort`, `IntegerShort`.

Retrieval methods: `GetBoolean`, `GetString`, `GetInteger`,
`GetDuration`, `Required`, `RequiredInteger`, `RequiredPositional`,
`Positionals`, `Argument`, `ArgumentCount`, `Slice`,
`PositionalFallback`.

### Subcommand main (multi-operation tools)

```go
func main() {
    s := instrument.NewCommandLine(constant.Identity)
    defer func() { s.Flush(recover()) }()
    t := terminal.New(s)
    c := client.NewEnvironment()
    defer c.Close()
    o := go<tool>.New(c, t)
    argument.CobraInstrument(o, s)
    argument.CobraStamp(o, constant.Identity)
    argument.CobraExecute(o)
}
```

`go<tool>.New` takes what `main` built and returns the root with every
subcommand on it - the seam a test drives with a mock client, without a process
to exit:

```go
func New(
    c face.Client,
    t *terminal.Terminal,
) *cobra.Command {
    result := &cobra.Command{
        Use:   constant.Identity.Usage(),
        Short: constant.Identity.Description(),
    }
    result.AddCommand(listItems(c, t))
    result.AddCommand(createItem(c, t))

    return result
}
```

#### Telemetry and the version stamp

`argument.CobraInstrument` records CLI telemetry for every command under
its full path (`gonix character list`): success after the command runs,
error when a panic ends it, through the deferred `Flush`. A root's own
`PersistentPreRun`/`PostRun` keep running. `instrument.NewCommandLine`
waits at most half a second at exit for the record to send, so an
unreachable telemetry host never holds a shell. Commands do not record
individually; an `os.Exit` inside a command skips both the record and the
flush.

`argument.CobraStamp` gives Cobra the build's version: the same
block every tool prints on `--version`, or the JSON report with `--notation`.
Cobra handles `--help` natively. Identity provides `Use` and `Short` on the
root command.

`argument.CobraExecute` runs the root. An unknown flag on any command
prints the error and that command's usage to stderr and exits 2. Any
other error from `Execute` - a `RunE` failure, an unknown subcommand, a
wrong argument count - still panics into the deferred `Flush`.
No option struct - each subcommand owns its own flags.

#### One file per subcommand

Each subcommand lives in its own file and returns a `*cobra.Command`:

```go
func createItem(c *client.Client) *cobra.Command {
    var name string
    result := &cobra.Command{
        Use:   "create-item [value]",
        Short: "Create a new item",
        Args:  cobra.ExactArgs(1),
        Run: func(
            _ *cobra.Command,
            arguments []string,
        ) {
            fmt.Println(c.Create(arguments[0], name))
        },
    }
    result.Flags().StringVar(
        &name,
        "name",
        "",
        "Item name",
    )

    return result
}
```

Subcommand flags use `result.Flags().StringVar` (bound to local
variables), not the argument instance. Required flags use
`result.MarkFlagRequired`.

## Mandatory and optional dependencies

A client package reading its own environment offers one or both
constructors:

- `NewEnvironment()` for a dependency the program cannot run
  without. It uses `environment.Required`, so a missing variable
  panics at startup - the correct outcome when the program would be
  useless anyway.
- `NewOptional()` for a dependency the program works without. It
  returns nil when the dependency is not configured, and the caller
  gates on that:

```go
if claude := client.NewOptional(); claude != nil {
    // construct and register the feature
}
```

The nil propagates as the feature's own absence rather than a
separate flag - a nil client means no worker, no store, and the
tools it serves never register. One judgment, made where the
knowledge lives, instead of every consumer testing a variable
itself. Where consumers hold the client's face, `NewOptional` returns
the face: a nil `*Client` stored in an interface is not a nil
interface, and every `!= nil` downstream would pass.

Each package names its own discriminator: the variable that carries
no sensible default. For goclauded's client that is the token, since
host and port fall back to localhost.

Offer `NewOptional` from a package whose consumers are not all
known. A program that controls its own deployment can require
whatever it likes.

### A spawned binary inherits no environment

`environment.Required` at main scope assumes the invoker supplies a
shell environment. Three invokers do not: a CI job, a launchd agent,
and a browser spawning a native messaging host. Each gets a near-empty
environment - a native messaging host is handed
`PATH=/usr/bin:/bin:/usr/sbin:/sbin` and nothing else - so a Required
read exits 1 before the program does anything.

The failure is quiet, because exiting on a missing variable prints one
line to stderr and the parent rarely shows it. Firefox reports only
`port disconnected: no reason`.

So a binary whose invoker's environment is beyond our control takes
`NewOptional` - `gobuild` on GitHub runners, where no locator can be published,
and `goffrelay` under the browser's trimmed environment. A spawned binary whose
environment is ours to set - a Claude Code hook, a launchd agent's plist, our
own CI - keeps `New`, and the variable goes where its invoker reads it from. Any
Required read a daemon needs moves inside the branch that only the serve path
executes. For a daemon with import or install modes that return before
serving, the same applies to those modes.

## Instrument Integration

Every program creates an instrument at the top of `main()`, before any other
work - `instrument.New` for a daemon, `instrument.NewCommandLine` for a CLI. The
one exception is a binary whose environment is beyond our control, which takes
the optional reporter (below). `pkg/instrument` bundles the observability pair -
the Sentry reporter and the telemetry recorder - behind one constructor and one
exit defer.

```go
s := instrument.New(constant.Identity)
defer func() { s.Flush(recover()) }()
```

The Sentry release is the tag the build is on or follows
(`stamp.New().Tag()`), read by the reporter itself.

- `Recorder()` and `Reporter()` expose the halves as `face.Recorder`
  and `face.Reporter` for downstream components
- `RecordCommand(name)` records a successful CLI command; it takes a
  string so the package stays cobra-free
- A flat CLI hands the instrument to its argument instance before parsing,
  `a.Instrument(s)`: a successful `Parse` begins the command under the tool's
  name, and the deferred `Flush` records it - success when nothing panicked,
  error when a panic ended it. Its exits go through the terminal (below), which
  records the outcome first; the instance's own `Required` exits and
  `resolve.ExitOnLoadFailure` exit without a record
- The recorder reads `GOTELEMETRY_HOST` and `GOTELEMETRY_PORT`
  (falling back to localhost and the 8080 listen default), speaking
  https unless `GOTELEMETRY_INSECURE` is set
- Daemon `Run()` accepts `face.Instrument` and pulls the halves where
  it wires them; the concrete `*instrument.Instrument` never crosses
  `Run()`

## Reporter Integration

A binary whose environment is beyond our control - `gobuild` on GitHub runners,
`goffrelay` under the browser - records no telemetry and creates the optional
reporter directly (A spawned binary inherits no environment, above). It
captures unhandled panics and provides error reporting to all downstream
components.

```go
r := reporter.NewOptional(constant.Identity.Name()).Start()
defer func() { r.RecoverFlush(recover()) }()

// ... flag parsing, option construction
Run(o, r)
```

- Reporter is always created - empty locator produces noop behavior
  internally (no branching, no nil checks)
- Reporter is the first thing in `main()` so the defer runs last
- `RecoverFlush` captures the panic, flushes to Sentry if configured,
  prints the panic value, and exits
- The reporter is passed as a separate `Run()` parameter, not on the
  option struct (option structs hold configuration, not constructed
  dependencies)
- `Run()` accepts `face.Reporter` (the interface), not the concrete
  `*reporter.Reporter`

See `pillars.md` for the full wiring pattern including logger and
recovery middleware.

### Direct exits and the reporter

`main` exits directly for expected conditions - a parse error, a check that
found something (`gocheck` exits 1 when a stage reports findings) - and the exit
bypasses the reporter defer on purpose: these are not crashes and should not be
reported as errors. The reporter covers unexpected panics only.

### Exit codes

Exit codes are `0` for success and `1` for every failure. Nothing
distinguishes failure kinds by number - the response body already
carries that, and `error-handling/README.md` (Answering an error)
defines how: an uncaptured answer returns the `Error` schema with no
`event_identifier`, a captured one `ErrorResponse` carrying one.

A CLI client that talks to a daemon prints the response body and exits `1` when
the status is 400 or above. Both cases bypass the reporter: an uncaptured answer
is one Sentry has no use for by design, and a captured failure was already
captured daemon-side - the `event_identifier` in the body is the handle for it,
so capturing again would duplicate one failure as two events. Only transport
failures reach the reporter, through the normal panic path. A daemon's client
of another daemon follows the same rule: `refusal.New` turns a body carrying a
non-empty `event_identifier` into the shared class `reported`, which is never
captured again (`error-handling/external-api.md`).

A CLI emits and exits through a `pkg/terminal` `Terminal` built in `main` from
the instrument (`t := terminal.New(s)`); a Cobra CLI hands it to each
subcommand beside its client. `t.Emit(response)` prints the body to stdout,
or at 400 and above to stderr and exits `1`; `t.Exitln` and `t.Exitf` write
to stderr and exit `1`, `t.Exit` exits with a code, and `t.Noticeln`
writes a notice to stderr without ending the command. A typed client's
response is checked before its `JSON200` is read - `t.Reject(r.Status(),
r.Body)` when it is nil. `t.Blockln` is for a protocol exit that is neither
success nor failure, such as a hook refusing a tool call: the command records
`blocked`. A daemon client's token comes from its `NewEnvironment()` in `main`,
so a missing token exits before any command begins. A token one command alone
needs is read inside it through `t.Required`, which ends that command as
`error`. Results go to stdout, failures to stderr, so a pipe receives only
results. Every exit records the running command's outcome in telemetry and
flushes it first - still without the reporter. A command that calls `os.Exit`
directly records nothing; that is the shape the terminal replaces.
