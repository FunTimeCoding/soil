# Lifecycle Spec

How `pkg/lifecycle/` starts servers and workers and closes them on a signal,
and what a worker or server owes it. Read it before writing a worker or
adapting a type to run under lifecycle. How a daemon's `Run` uses it is in
`service-tool/README.md`, Run.

## Order and ownership

Components start in the order they are registered and close in reverse, so a
worker registered before the server that needs it is ready before traffic
arrives and outlives the server on the way down. The lifecycle owns what is
registered: `Close()` releases every component, and the caller doesn't close a
registered server or worker a second time. When registration depends on a
condition, keep the lifecycle in a variable and add to it; `Serve`
closes it either way.

`Serve(x)` runs every component, waits until the process root `x` ends, and
closes; the lifecycle catches no signal itself. The root is
`go:pkg/interrupt.DaemonContext`, made in the daemon's `main`: SIGINT, SIGTERM
or SIGHUP cancels it, nothing ends the process on a timer, and a second signal
exits 130 at once, so a `Close` that hangs can still be stopped. A daemon that
stops on a signal therefore runs its `Close` and exits 0
(`TestServeServesWhileRootIsLive`, `TestWithoutGraceSecondSignalExitsAtOnce`).

The same `main` runs as a Windows service. `go:pkg/interrupt.RunDaemon` hands
over to `pkg/windows_service` when Windows started the program, and there a stop
or shutdown request cancels the root, since Windows sends a service no signal. A
service has no console and no private environment - every account can read its
registry key - so settings come from `<program>.env` and output goes to
`<program>.log`, both beside the program, with a crash's trace in the log. A
daemon that ends unasked reports a failure, which the service's recovery action
acts on (`TestBodyEndingUnaskedIsFailure`). Its tests carry the `windows` build
tag and are cross-compiled and run on a Windows host.

The builder closes what it built, and a type owns what its `Close` reaches.
Embedding a closable promotes its `Close`, which claims that ownership, so a
type embeds one only when it built it or declares a `Close` of its own that
releases it; a test double arranged for release, or a client handed in, goes in
a named field. `unclosed_resource` holds it.

## Workers

A worker is a `face.Worker`: `Start(x)` and `Close()`. `lifecycle.Run(x)` hands
every worker the process root, and a worker runs its goroutines on a
`go:pkg/lifecycle/cancel_scope.Scope` opened on that context in `Start`, so a
stop reaches them before the lifecycle gets to `Close`
(`TestTickContextEndsWithStartContext`, `TestCancelledStartEndsRunnerLoop`).
`Close` ends what the worker started - goroutines, tickers, stop channels - and
what it built, cancelling the scope itself: tests and starters outside the
lifecycle close workers whose context is still live. A worker that takes work
from callers runs it on the scope's `Context`, which answers only between
`Start` and `Close`, and refuses work outside that window. A service or client
it was given belongs to whoever built it, and stays open.

`Close` has to be safe on a worker that never started, because the lifecycle
closes everything registered and tests close workers they only called into. So
whatever `Close` uses is built in the constructor, not in `Start`; a scope
cancelled before it opens ends the moment it does. It also has to be safe twice:
the lifecycle closes a daemon's worker, and the daemon closes it again
(`service-tool/daemon.md`, Workers). `pkg/operation_clock` builds its scope and
its `finished` channel in `New`, so its `Close` holds both:

```go
func (c *Clock) Close() {
	c.scope.Cancel()
	c.started.Do(func() { close(c.finished) })
	<-c.finished
}
```

A client's `Close` stops what it started - a WebSocket, a keep-alive, a
reconnect loop - and, under the lock that loop takes, refuses work afterwards.

## Draining workers

Work that must not be cut off mid-flight also implements `face.Drainer`.
`Close` then asks it to finish and may return before it has; `Finished()`
closes once the work has really stopped, and `Interrupt()` forces the stop.
`pkg/provision/runner` is the example. A drainer that never started has to
close `Finished` on `Close`, or the lifecycle waits out the whole grace period
for work that never began.

The lifecycle gives drainers the termination grace, 30 seconds like the
Kubernetes default, before interrupting them. Tests shorten it with
`WithGrace(d)` to reach the interrupt path in milliseconds.

## Servers

`server.New(identity, &o.Web, r, setup)` builds a server, and the lifecycle
takes it through `WithServer`. `WithProtected()` adds read and write limits for
its ordinary requests (Timeouts). A test serves on a pre-bound listener from
`system.ClaimPort()` through `WithListener`, and the server takes the listener
and closes it.

## Timeouts

An ordinary request is short and gets a limit. An event stream stays open for
as long as the page does, so its connection has none, only each write on it.

| Limit | Applies to | Stops |
|-------|------------|-------|
| `RequestHeaderTimeout` | every server | slowloris: headers sent slowly |
| `WithProtected()`, read | every request | a body sent slowly |
| `WithProtected()`, write | pages and REST | an answer that takes too long |
| `PushTimeout` | each write to a stream or MCP | a reader that stopped reading |

`go:pkg/web.Server` sets the header limit, which is over before a handler runs
and so never reaches a stream (`TestServerLimitsRequestHeader`,
`TestUnfinishedRequestHeaderDropped`).

A write deadline belongs to the connection, not to the write it was set for.
Over HTTP/1 one that passes on a quiet stream goes unnoticed until the next
write. Over HTTP/2 Go resets the stream the moment it passes, even with nothing
being written, and the browser reconnects and renders the whole page again,
forever. HTTP/2 is what a daemon speaks once it serves TLS itself with
`WithDefaultCertificate()`; behind the gateway the same code runs over HTTP/1
and hides the mistake. So a deadline on a stream is set before a write and
lifted after it, which `go:pkg/web/limited_writer` does, and a change here is
tested over both protocols (`TestQuietStreamDeliversLatePush`). The limit
covers the write alone, not the queries a render makes first
(`TestSlowRenderDeliversPush`), and a stalled reader still ends its stream
(`TestStalledReaderEndsStream`).

Every event stream goes through `layout.HandleRequestServerSideEvent` or
`layout.HandleServerSideEvent`, which share one loop, and every MCP route
through the mount in `pkg/generative/model_context/server`. Both write through
the limited writer, which lifts the server's own write limit first, so
`WithProtected()` is safe on a server that has them. Without that, a tool call
slower than the limit finishes its work and only the answer is lost, logged as
a success (`TestSlowToolAnswersOnProtectedServer`). A new kind of long-lived
response goes through the limited writer too.

## Middleware

`WithMiddleware(a, b)` puts the first outermost. A daemon with a registry hands
it `m.Traffic` before its recovery, so a panic is counted as the 500 the caller
got (`TestFirstMiddlewareOutermost`). `go:pkg/metric.Metric.Traffic` measures
what the server serves:

| Series | Labels |
|--------|--------|
| `served_request_duration_seconds` | `route`, `code` |
| `served_streams_opened_total` | `route` |
| `served_streams_open` | `route` |

The route is the pattern the server's own mux matched, never the path. A guard
copies the request on its way in, so a REST tree mounted behind one reads as its
mount and not as its operations. A stream is a GET answering with events,
or a WebSocket; it is counted when it opens and stays out of the durations. An
MCP call is a request even when its answer is streamed
(`TestTrafficCountsStreamedAnswerAsRequest`).

A middleware that wraps the response has an `Unwrap`, or the limited writer
can't reach the connection and the write limits stop working without an error
(`TestQuietStreamOutlivesLimitBehindTraffic`).

## Health and version

Every server answers `route:/health` with 200 and `route:/version` with the
build report from `pkg/stamp`, both on its own. A daemon doesn't register
either, and no OpenAPI spec declares them. Kubernetes probes dial the health
route on the web and metric ports, past the ingress, and the version route is
the ground truth for a rollout where the image tag is only a claim, so both
stay outside any authentication a daemon adds.

## Adapting a type

A type becomes a lifecycle worker in three moves. Runtime parameters move into
the constructor, so `Start` takes only the context. A callback passed to `Start`
becomes an option, such as `WithSubscriber(fn)`, that `Start` reads from the
struct. A type that owns its own `*http.Server` becomes a route registrar with a
`Mount(g *guard.Mux)` method, and the lifecycle does the serving.

## Soil workers

`pkg/operation_clock` runs a function periodically. `pkg/system/reaper` reaps
zombie processes: a daemon that runs subprocesses is PID 1 in its container, and
Go's runtime never reaps the grandchildren reparented to it, so they pile up.
`reaper.New(r, registry)` is registered before every other worker, so it is
reaping before any subprocess starts. Pure HTTP clients and MCP bridges don't
need it.
