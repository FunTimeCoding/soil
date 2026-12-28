# Infrastructure error handling

How errors are handled inside a daemon - in stores, workers and web handlers,
toward peers, and on long-lived connections. Read it before calling a peer
from a daemon, holding a connection open, or writing a worker.

## Stores, workers and web handlers

Store methods return `error`, and each caller handles it by its context: a web
handler with `errors.Panic` under recovery, MCP and REST by class
(`README.md`, Answering an error). A store method that only a worker calls may
`errors.Panic` inside, under the worker's recovery.

A worker runs each iteration through `recovery.Recovery` from
`pkg/errors/sentry/recovery`, built in its constructor; `w.recovery.Run(w.poll)`
reports a panic and keeps the loop going.

A web handler answers a service error by class through `view.Answer`, and a
form submit through `view.AnswerForm`, which sends a quiet class back to the
form instead (`service-tool/web.md`, Form Errors). A web package exposes a
`Recovery` delegate wrapping `view.Recovery`, so a panicking error of a quiet
class is
shown without being reported. A daemon without a web package uses
`web.RecoveryMiddleware`, a plain 500 on purpose: on REST, a quiet class
reaching it means an operation is missing its branch.

Rendering a page and pushing an event write the response last, through
`web.PanicWriteError`, which turns a connection the caller dropped, or a write
the caller stopped reading until its deadline passed, into `caller_left` - an
expected class that stays out of Sentry, since nobody is left to read the
failure. Which writes have a deadline is in `../lifecycle.md`, Timeouts. Render
and push functions return nothing. A guarded call whose own context ended
comes back as `caller_left` the same way (`go:pkg/peer/Guard.Attempt`): the
caller stopped waiting, so the failure is nobody's to answer or report. An
unguarded call - a store query on the caller's context - returns a bare
`context.Canceled`, which the classifier reads as the same class, ahead of
whatever the cancelled call failed with; it answers nginx's 499, client closed
request (`TestCallerLeavingAnswersClientClosedUncaptured`). Postgres's own
"query cancelled" code arriving with it stays the caller's
(`TestCancelledCallerQueryIsCallerLeftNotTimeout`); without a cancelled
context it is the server's statement timeout.

## Peers

A peer is what the daemon dials, another daemon or an upstream, and everything
for talking to one is under `pkg/peer/`. A client that dials in, such as a
browser extension, is not a peer and has no guard.

A peer is required when a surface has no answer without it: `Run` waits for it
through the daemon's `Wait` (`go:pkg/peer.Guard.Wait`, on the root `Wait` is
given) before the lifecycle starts, and panics if it never comes. A peer only a
worker reads, or one a surface can answer without - from its own store, or as
`unavailable` - is guarded but not waited on, so an absent peer stops only what
needs it. The daemon decides this per peer where it builds the guard; it follows
from how the peer is used, so no flag changes it. The environment decides only
whether the peer exists.

The daemon builds one `go:pkg/peer/Guard` per peer and hands it to every
service that calls the peer, and to `Run` through `Workers()`, first. A service
holds the peer's full face beside the guard, with no adapter between them, and
runs each call inside the operation - `peer.Guarded` for a call returning a
value, `g.Attempt` for one returning only an error. From
`pkg/tool/gobackrestd/service/latest.go`:

```go
stanzas, e := peer.Guarded(x, s.guard, s.client.Stanzas)
```

A peer with several instances is held per instance as an
`go:pkg/inventory/instance_client.Client`, called through its own `Guarded` and
`Attempt` (`multi-instance.md`, The daemon).

The `unguarded_peer` analyzer holds that rule. `Attempt` fails at once with
`unavailable` while the peer is down and hands every other error back for the
caller to answer by class. A caller answers `unavailable` as itself - a 503
over REST, a tool failure naming the peer - and leaves the reporting to the
guard, which has already done it. `Do` additionally reports each distinct
refusal once, for a caller that reports nothing itself, within what the
registry below leaves it.

That 503 speaks of something behind the daemon answering it, so the guard one
hop further back does not take it as that daemon down. `refusal.New`, the
decoder of a daemon's answers, wraps a 502, 503 or 504 as `relayed`
(`go:pkg/errors/relayed`) - still `unavailable` for every branch that answers
it - and `Triage` passes a relayed error through instead of opening an outage,
so the peer stays up and every other call to it goes on
(`TestRelayedAnswerLeavesPeerUp`, `TestRefusalRelaysDaemonGatewayAnswers`). An
outage is the failing edge's, recorded once there: a peer on a sleeping
workstation is the outage of the daemon that dials it, not of that daemon's
callers. A 429 is the daemon
throttling itself and stays unrelayed. An upstream's 503 speaks of the upstream
- OpenBao sealed - and its own library classifies it through
`refusal.NewTable`, so it still opens the guard
(`TestUpstreamTableLeavesGatewayUnrelayed`). Cloudflare's 520 to 524 say the
site behind it is down, so the table reads them as the upstream unavailable,
unrelayed like its 503 (`TestTableAnswersCloudflareOriginStatusesUnavailable`).

A refusal or an outage is a condition rather than a fault, so its home is a
series an alert reads. The guard counts what each caller got back - `ok`, or
the error's class, `unclassified` when it has none - and leaves a call its
caller abandoned uncounted, since it says nothing about the peer. `Outcomes`
hands the counts out and `Unavailable` the state; the guard knows nothing of
Prometheus. A daemon serving a registry hands its workers to it in `Run`, the
same ones the lifecycle gets:

```go
m.Workers(d.Workers())
```

`go:pkg/metric.Metric.Workers` registers `peer_up{peer}` and
`peer_calls_total{peer, class}` over every guard and connection supervisor
among them, read at
scrape time, and times what they run: each call a guard lets through as
`peer_call_duration_seconds{peer}` - a call refused while the peer is down is
counted, not timed - and each tick of a named operation clock, listed itself or
through a worker's `Ticker`, as `clock_tick_duration_seconds{clock}`
(`TestWorkersTimeGuardCalls`, `TestWorkersLeaveRefusedCallsUntimed`,
`TestWorkersTimeNamedClockTicks`, `TestWorkersFindWrappedClock`). A clock's
name is required where it is built and is a constant in
`<path>/constant/`; like any metric label it is frozen once deployed.
goaudit's `unmeasured_peers` holds the line. A guard built with an
address, and a supervisor whose connection has one
(`TestPeerHostNamesSupervisedLineHost`), also reports `peer_host{peer, host}`
at 1: the host alone, without
scheme, credentials, path or port, so a peer's place can be found from it
without the series carrying anything a caller configured beside the host
(`TestPeerHostNamesHostAlone`). Whether the peer's absence is expected is not
the daemon's to know; the series says where it dials, and whatever holds
intent joins on it.

One fact takes one channel. Registering claims each guard and connection
supervisor (`face.PeerClaim`); a worker owning a supervisor names it through
`face.PeerSource`, built before `Start`, because registering reads the worker
list before anything starts (`TestPeerCollectorReadsAndClaimsSourcedPeer`,
`TestClientSubscriptionNamesItsLineBeforeStart`). Once claimed, the series
become the outage's and the expected refusal's channel: a claimed guard no
longer reports an outage that lasts, and
`Do` reports a refusal only when `classify.Reportable` calls it a fault - an
`unclassified` answer still reaches Sentry, a `not_found` or `forbidden` is
the series' (`TestClaimedGuardReportsOnlyFaultRefusals`,
`TestPeerCollectorClaimsItsGuards`). So a registry must be scraped: one nothing
reads would leave its guards' outages nowhere. A guard no registry claims, in a
daemon that runs only on a workstation, keeps Sentry as its only channel and
reports both as before (`TestUnclaimedGuardReportsEveryRefusal`).

An expected condition is counted in a series, not logged and not reported. A
failure caused on the caller's own side is one: `suspended`, a connection
failure while the host is suspended (`face.Suspension`), and `absent`, a
missing local device, which leaves a connection supervisor detached rather than
down (`peer_detached`). Neither starts an outage
(`TestSuspendedFailureIsCountedNotOutage`,
`TestAbsentDeviceIsDetachedNotOutage`).

A peer that is a desktop application is closed by its user, which is no outage
either. Its guard is built `WithApplication()`: a refused connection then means
the application is not running, so the guard reads detached while the caller
still gets `unavailable`. An application that accepts and never answers stays an
outage, and one that is closed after hanging ends it
(`TestRefusedSocketDetachesApplication`, `TestHangingApplicationStaysOutage`,
`TestHangingApplicationClosedEndsOutage`). A peer daemon never takes it, because
nobody closes a daemon on purpose. Whether a connection was refused is asked of
`go:pkg/errors/connection.Failure.Refused`, never of the raw system error, which
the requester has already translated.

A tick collecting from several peers returns each failure separately, because
`errors.Join` classifies as its first match and one outage would hide a real
failure beside it.

A peer's `Reachable` asks `route:/api/reachable`, which `guard.New` serves
behind the token, so it proves the peer accepts this daemon and not only that
it runs; no OpenAPI spec declares the route. `Reachable` reads the state the
calls depend on - a store that answers health while sealed would mark the peer
up on every probe and down again on the next call. For a daemon peer an
answered probe is the peer up, a relayed 503 included: what the daemon cannot
reach behind it is its own guard's to record. `route:/health` is liveness
for orchestrators, and passes with a wrong token, so it isn't a peer probe.

A call carries its caller's context, so a hang-up and the trace both reach the
peer. A write that must finish once begun - a message posted, a change of
several steps - takes `context.WithoutCancel` of it, and a guarded call that is
one write says so with the guard's write form, `go:pkg/peer.Guard.Write` or
`go:pkg/peer.GuardedWrite`, rather than wrapping its context by hand; `Attempt`
and `Guarded` stay for reads. The function a guard runs calls with the context
the guard hands it, never the caller's from outside: the guard's own
cancellation reaches the transport only through it. A guarded call that reads
and then writes keeps `Attempt` and wraps only its write. Work no caller started
runs under its worker's context, which descends from the process root. Work a
caller and a tick both start takes the caller's context under `WithoutCancel`
when a caller starts it and the tick's own otherwise. A failure that follows its
own context's end is the shutdown, not an error: a tick reports nothing once its
context is done, and `go:pkg/errors/sentry/recovery.Recovery.RunContext`
reports a panic only while its context lives
(`TestRunContextStaysSilentOncePanicFollowsCancellation`).

A command writing across systems with no transaction between them - files on
disk, an index, a daemon's queue - cannot promise to finish once begun: a
crash or a second Ctrl-C ends it as surely as a hang-up, and a CLI's root
exits two seconds after the first signal. It converges instead. Each step
reads whether its work is already done, the command stops at a step boundary
when its context ends, and running it again finishes what was left; a marker
written first and removed last tells a resumed run from a collision.

The context reaches the transport, not only the guard: a context stopping at
the guard only makes `Attempt` abandon a trial whose failure was real, so a
peer's client takes one in every method. Over an upstream library taking none,
the client dials with it and closes the connection when the caller hangs up;
over a socket it writes with it and stops waiting once it ends; over a library
whose context is its session it runs each call on a child of that context that
ends with the caller, so a hang-up aborts the call and keeps the session. A
helper pooling clients takes the caller's context and hands its callback the
guard's beside the client. A token refresh keeps its own context, since it
rotates the refresh token before saving it and a hang-up between the two
would lose it.

## Supervised connections

A long-lived connection - a WebSocket, an event stream - is supervised by
`go:pkg/peer/connection_supervisor.Supervisor` instead of a guard, since there
are no calls to fail fast and a probe can't tell whether it reconnected. The
connection implements `face.Connection`: `Open` dials, authenticates and
subscribes, `Serve` reads until the connection ends and says why, and `Close`
releases it.
A type that is already a worker goes through
`connection_supervisor/connection_adapter`.

A peer answering the dial with an HTTP status maps it through `refusal.New`; a
missing local device answers `absent`. `WithReport` hands edges and refusals to
a terminal UI rather than the log, where log lines would tear the display.
`Unavailable` gives the surfaces the supervisor's state, and `Done` is for a
consumer that must close a channel the session feeds.

A pool that keeps a connection between calls, such as an SSH shell, forgets
one that answered `dropped` through `go:pkg/inventory/pool`'s `Forget`. The
error still reaches the caller, nothing is retried, and the next call
redials.

## Sentry context

An error carries its own context by implementing `face.BodyProvider` for a
response body or `face.ContextProvider` for a named map, and the `BeforeSend`
hook attaches it at the single report. Reporting at the throw site and then
panicking with the same error makes a second issue with no context, so an
error is reported once, at the recovery boundary.

## External processes and batch file removal

A command run through `run.Start` fails with a `*command.CommandError` that
carries the command line and output as context, with a short message so Sentry
groups it. A caller that inspects the failure before deciding - parsing a
tool's output to retry with other arguments - uses `run.New().NoPanic()` and
reads `c.Error`.

In a batch, a failed file remove is reported rather than panicked: the file
stays, and the next run removes it.
