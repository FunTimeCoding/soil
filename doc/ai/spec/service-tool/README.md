---
base: pkg/tool/gonetboxd
---

# Service Tool Spec

How a long-running service tool is laid out and started: a daemon owning
services, stores and workers, served through lifecycle. Read it before
creating a daemon or changing how one starts. `pkg/tool/gonetboxd/` with
`cmd/gonetboxd/main.go` is the example to copy. The leaves go deeper:

- `daemon.md` - the one owner, services, stores, workers, the command-line split
- `client.md` - external API clients, Must pairs, the Find shape
- `web.md` - the HTML web package, guarding, recovery, form errors, the view

REST is generated from an OpenAPI spec (`generated-api.md`), and MCP lives in
`<path>/model_context/` (`model-context.md`).

## Layout

A daemon `pkg/tool/go<tool>d/` holds `run.go`, `option/`, `daemon/` (with
`new.go`, `mount.go`, `workers.go` and `close.go`), `service/`, `store/`,
`face/`, `migrate/`, `constant/`, `server/`, and `unit/` with its
`guard_test.go`.

A daemon with one set of use cases keeps them in `<path>/service/` as
`service.Service`. One with several splits them by noun -
`<path>/service/book/`, `<path>/service/loan/`, each a `<noun>.Service` - and
`service/` then holds only those directories. The split follows what each set
touches rather than the kind of operation, so each package stays small. Stores
split only along consistency boundaries (`daemon.md`, Stores).

goaudit holds every daemon to this layout through `missing_service`,
`mixed_service`, `service_imports_mapper`, `run_builds_clock`,
`run_builds_client`, `daemon_not_closed`, `missing_service_mount` and
`stray_package` (a top-level package outside `../package-taxonomy.md`'s
roles), and checks `surface_holds_daemon` everywhere.

## Flags and the option

`main` registers `a.Web()`, plus `a.Metric()` for a Prometheus exporter and
`a.Database()` or `a.Lite()` for storage (`database.md`), then fills the option
with `o.Read(a)`; the rest of `main` is in `entrypoint.md`. The option embeds
`option.Web` from `pkg/web/option`, so `o.Address`, `o.ServiceTokens` and
`o.Authorization` read as its own fields, and `Read` takes the tokens from
`SERVICE_TOKEN`. A daemon with authentication defaults `Authorization` to
`client.NewEnvironment()` in `option.New()`, and that client reads its own
`AUTHORIZATION_*` variables and `PUBLIC_LOCATOR`.

Each flag resolves from the flag, then the environment, then its default,
through `environment.Fallback`, so `--help` shows the default actually in
effect. Credentials come from the environment rather than the command line.
The option carries the joined listen address rather than a bare port; a
surface without flags, such as an example or a callback server, uses
`web.AddressPort` for the same resolution.

Where a daemon listens depends on where it runs:

| Where | Listen setting |
|-------|----------------|
| local, the default | loopback, with a unique `--port` in the Procfile |
| local, serving other hosts | `--bind-address 0.0.0.0` in its launch entry |
| Kubernetes | `BIND_ADDRESS: '0.0.0.0'` in the environment |

The metrics exporter (`--metric-port`) binds all interfaces unless its bind
address names one; a host reachable from outside its network narrows it to a
private address. `a.Metric()` always serves it, on 9090 by default. A daemon
that also runs beside others on one machine registers `a.OptionalMetric()`,
whose port defaults to 0: it serves no metrics until a port is given, because a
shared default would stop every daemon but the first. Its `Run` then registers
its workers' peers and the metric server only when `o.Metric.Address` is set,
since a claimed guard nothing scrapes reports nowhere
(`../error-handling/infrastructure.md`, Peers).

## Run

`Run` builds the daemon and wires lifecycle, and builds no client, service or
clock itself. From `pkg/tool/gonetboxd/run.go`:

```go
func Run(
	x context.Context,
	o *option.Netbox,
	i face.Instrument,
) {
	r := i.Reporter()
	t := i.Recorder()
	l := i.Logger()
	m := metric.New()
	d := daemon.New(o, l, r, t, m)
	defer d.Close()
	errors.Panic(d.Wait(x))
	c := lifecycle.New(l)
	c.WithWorkers(d.Workers()...)
	c.WithServer(
		server.New(constant.Identity, &o.Metric, r, m.Mount),
	).WithServer(
		server.New(
			constant.Identity,
			&o.Web,
			r,
			d.Mount,
		).WithMiddleware(m.Traffic, d.Recovery(r)),
	).Serve(x)
}
```

The order matters. `d.Close()` is deferred before the lifecycle starts, so the
daemon closes after every worker and server it handed over. `d.Wait` holds the
start until every required peer answers, and `Workers()` comes back guards
first. `x` is the process root its `main` makes with
`go:pkg/interrupt.DaemonContext` (`lifecycle.md`): a signal during `Wait` ends
it as surely as one during `Serve`, and either way the deferred `Close` runs
(`TestAwaitingPeerStopsWhenCallerStops`).

Every server is `server.New(identity, &o.Web, r, setup)`, and the option decides
the guarding: its tokens guard `Token` and `Session` routes, and with no tokens
the guard serves only `Open` routes and refuses a protected one at mount, so
nothing private starts unguarded. A set `Authorization` adds authentication. The
setup hands the mux to `d.Mount`, which registers every route; `run.go`
registers none. A guard with tokens serves `route:/api/reachable` itself
(`error-handling/infrastructure.md`, Peers).

The recovery middleware is the web package's `d.Recovery(r)` where the daemon
has one, and `web.RecoveryMiddleware(r)` otherwise (`web.md`).
`.WithProtected()` adds read and write limits (`../lifecycle.md`, Timeouts). A
second listener is a named `option.Web` on the option, such as `o.Metric`, whose
server mounts its own routes.

## Mount

`daemon/mount.go` holds the daemon's `Mount(g *guard.Mux)`, which mounts
everything the daemon serves - the REST tree, the MCP surface, the web surface -
and builds nothing: each surface was built in `New` and mounts itself
(`daemon.md`, Surfaces). It is `face.Mountable`, the shape the test harness
serves. A daemon with a second listener has a mount method for it beside
`Mount`, such as `MountLocal`, which mounts what that listener serves.

`Mount` is the production surface: the guard battery in
`<path>/unit/guard_test.go` starts it and asserts the whole authorization
contract (`testing/served.md`), and goaudit requires both. A route registered
anywhere else would escape the guard and the battery alike.
