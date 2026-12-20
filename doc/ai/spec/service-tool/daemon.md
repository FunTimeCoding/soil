---
base: pkg/tool/goclauded
---

# Daemon

How a service tool's daemon owns what it builds, and how its services, stores
and workers divide the work. Read it before adding a service, a store, a
worker or a client to a daemon. `pkg/tool/goclauded/daemon/` is the example,
in `new.go`, `clocks.go`, `workers.go` and `close.go`.

## The daemon

Every daemon has one `daemon.Daemon`, small ones included. It is the only
owner `Run` holds: it builds everything, closes what it built, and does no
work of its own. It takes configuration - the option, a logger, a reporter,
a recorder when it serves a surface, and a metric registry when its workers
export gauges - and builds the rest in order: the database (`relational.Open`,
`migrate.AutoMigrate`, then the stores, `database.md`), the clients, pools and
peer guards, each service from the parts that service uses, and then each
surface over its services (Surfaces, below).

Each thing the daemon owns sits in exactly one field, because the same guard
in two fields reads as an owner that is never closed. `Close` closes
everything the daemon built and nothing it was given. A daemon that owns
nothing has no `Close`, and `Run` defers nothing.

A client enters the daemon as a factory on the option: a function returning
the client's face, set to the real constructor in `option.New()`, or in `main`
when the environment decides whether there is one. The daemon calls the
factory once and closes what it returns when that has a `Close`. It is not
handed a finished client, since whoever closed one would be closing something
it didn't build, so a factory builds what it returns. A tester wires a daemon
the same way: a recording mock, which owns nothing, is returned as it is, and a
real client is built inside the factory - a tester's slot for one takes a
factory, not a client - so the tester never releases it too.
`unclosed_resource` flags a factory returning a resource it did not build. A
pooled client's factory takes the instance -
`func(*instance.Instance) (face.<Name>Source, error)` - which is the build
function `pool.New` takes.

A client the environment may leave out, through a nil factory or a
configuration that's switched off, is built only when present. The services
that use it answer `not_configured`, and a surface asks the service rather
than testing a field for nil.

The option holds what `main` decides once: addresses, tokens, a parsed
inventory, and factories, which own nothing until the daemon calls them.
Nothing live sits on it.

A daemon with required peers has a `Wait` that waits on each required peer's
guard in turn. `Run` calls it right after building the daemon and panics on
its error, so the daemon serves only once every required peer answers
(`error-handling/infrastructure.md`, Peers).

## Surfaces

Each surface package builds itself in its `New` from the services it calls,
the reporter and the recorder, and mounts itself in its `Mount(g)`: REST in
`<path>/server/` builds its strict handler, wrapped in
`web.RecordingMiddleware` on that recorder, and keeps it as `interfaceTree`,
token-mounted on `InterfacePath`; MCP in `<path>/model_context/` builds its
server through the mark builder `WithRecorder` (`model-context.md`); the web
surface in `<path>/web/` builds its views (`web.md`). The daemon builds each
surface in its own `New`, holds it in one field named after its package, and
its `Mount(g)` only mounts them, so the recorder enters the daemon once and
reaches every surface from there. A surface that holds a resource has a
`Close` the daemon's `Close` calls, as the MCP server does. A surface serving
a second listener has a mount method for it, such as goprocessd's REST
`MountLocal`. goaudit holds this: `unbuilt_strict_server`,
`strict_middleware`, `unrecorded_model_context` and `dropped_recorder`
(goaudit's design, Wiring).

## Faces

A face describes one client in full, and its mock implements all of it. An
upstream client's face is what its factory returns; the daemon client's is
`face.Client` (`generated-api.md`).

Code shared between daemons and tools takes a role interface instead - only
the methods it calls, beside the full face, such as `FloatSource`. A client,
its mock, or a service's guarded method fills it through a function type in a
sub-package of the face (`go:pkg/prometheus/face/float_source_function`).
Beyond those two, faces are whole: none is partial or mirrors another, and
neither the daemon nor a service has one.

## Services

A service holds only what the daemon built it with: the stores, clients and
guards it uses and the other services it calls. It doesn't hold the daemon -
the daemon holds the service, so that would be an import cycle. A service
that calls another receives it as a constructor parameter, so the daemon
builds them in dependency order and calls between services run one way.

State that only one service uses, such as a waiter map or a cache, is that
service's own field. A view that combines several services - a member's page
with their loans and holds - is a service of its own, built with the services
it reads and named for what it shows.

The service validates. A surface parses its request into plain values, calls
one operation and answers the error's class (`error-handling/README.md`), and
a check that lived in a route moves into the service, where every surface
shares it. An update gets the record, applies the change, checks and saves,
setting only the fields it was sent; applying the change inside the store
would hide the result from the check. A write that may still be refused is
staged and moved into place once every check has passed.

A value joined into a path, a URL, a selector or a script is checked as the
narrowest shape it can be - a bare name, a bare number - because an encoded
`%2e%2e` passes `http.ServeMux`'s cleaning.

A surface holds the services it calls and nothing beside them: no client,
store or guard to reach around them, and not the daemon. The daemon keeps no
method that only forwards to a service; the surface is handed the service.
The daemon's own work also lives in services rather than in a worker or in
the daemon, so a tick or an event calls one operation that returns its
outcomes.

A service reads paths and credentials through the option, not from the home
directory or the keychain, so a test can't reach the real ones. A service test
builds the service from its parts; a surface test goes through `Mount`, served
(`testing/double.md`). No test builds a surface over hand-wired services.

## Stores

A store borrows the mapper the daemon opened and has no `Close`
(`database.md`, Stores). It saves and fires nothing; the service notifies
after a write that succeeded.

One store serves a daemon whose tables commit independently. Where some tables
must commit together and others never do, the stores split along those
boundaries - one per aggregate, in `store/<aggregate>/` - and a transaction
stays inside one store. Tables one service owns outright get their own store;
tables several services write in one transaction share one.

A sequence that must commit together runs through the store's `Atomically`.
The store opens, commits and rolls back, and the service names the steps:

```go
func (s *Store) Atomically(apply func(*Store) error) error {
	return s.mapper.Transaction(
		func(t *gorm.DB) error {
			return apply(New(t))
		},
	)
}
```

Each step reads the store it was passed rather than the service's field, and
no service imports the mapper's package or opens a transaction itself. A
sequence reads from a peer before the transaction opens and tells a peer after
it commits, so no peer call happens while it is open.

## Workers

A worker is a `face.Worker` and closes only what it started or built; a
service or client it was given belongs to whoever built it (`lifecycle.md`).
A worker holding state or a connection - a guard, a runner, a socket - is
built by the daemon and reaches back only through function values it was
given. The daemon holds the worker, so the worker holding the daemon would be
an import cycle.

Each worker with state is a package of its own under `<path>/worker/`, named
for its content and its kind, and owns its clock where it has one:

| Kind | Holds | Example |
|------|-------|---------|
| `<content>_observer.Observer` | the last sample of external state | `go:pkg/tool/gocertificated/worker/expiry_observer` |
| `<connection>_watcher`, `_consumer`, `_supervisor` | a connection, a queue or child processes | `go:pkg/tool/gomattermostd/worker/socket_watcher` |
| `<content>_runner.Runner` | work it runs and the state between rounds | `go:pkg/tool/goterraformd/worker/apply_runner` |

An observer is the `prometheus.Collector` for its own series: its tick replaces
the sample under a mutex, and `Collect` builds the series from it at scrape. So
a series reads from where its state lives. A tick never `Set()`s a gauge; an
event is a counter or a histogram where it happens. A scrape never calls a
peer; state held elsewhere is sampled on a clock, and a failed read keeps the
last good sample. No second copy is kept of state a service already holds; a
collector reads it there (`go:pkg/tool/gogitlabd/metric/pipeline_collector`).

A worker that holds nothing but time is a clock over one service operation,
built from `pkg/operation_clock`:

| Constructor | For |
|-------------|-----|
| `operation_clock.New(op, l, r, interval)` | an operation on an interval |
| `operation_clock.NewDaily(op, l, r, at)` | an operation once a day at a time |
| `operation_clock.NewOnce(op, l, r)` | an operation run once |

`WithPace(f)` asks `f` for the next wait each round instead of the fixed
interval - gogitlabd polls faster while a pipeline runs, and goi9nd's world
runner keeps to the wall clock's whole seconds.

Every operation takes the tick's context, whether it calls a peer or not.

A clock keeps only its ticker, gauges, stop channel and recovery. Its `Close`
cancels the tick's context and waits for a tick in flight, so nothing the
daemon closes next is still in use, and a cancelled tick's result isn't
reported. No service holds a clock.

A clock that drains work a command leaves behind - an outbox, a sync pending -
can be woken rather than waited for. `Wake` runs a tick now, and `WakeSignal(c)`
runs one whenever the channel `c` signals, so the service owning the work owns
the signal and the clock built after it listens, with no reference back. Any
number of wakes during a tick run one tick after it, and a wake before `Start`
or after `Close` adds nothing.

`Workers()` returns the guards first, so they are running before anything
calls through them, and then the clocks (`goclauded`'s `daemon/workers.go`).
The lifecycle closes them and the daemon closes them again, so each `Close`
is safe to call twice.

## Daemon and command-line split

A daemon `go<tool>d` pairs with a command-line tool `go<tool>` that reaches it
through the daemon client (`generated-api.md`, The daemon client). A rule
about what the daemon's data means - which threads count as unresolved - is a
daemon operation rather than the command-line tool's, so every caller gets the
same answer.
