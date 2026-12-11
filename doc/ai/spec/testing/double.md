# Test Doubles

How tests stand in for the clients a daemon talks to: hand-rolled mocks, the
testers that build services around them, and fake upstreams. Read it before
writing a mock, a tester or a fake server. Mocks are hand-rolled structs over
the client's face (`conventions/interfaces.md`), with methods to change their
state during a test.

A mock reaches a service the way the real client does: the daemon builds the
client from the factory on the option and hands it to the services that use it
(`service-tool/daemon.md`). Tests that use mocks come in two kinds.

## Service tests

A service test stands in for the daemon. The home's `<noun>_tester` builds the
service from its parts - stores over an in-memory mapper, the mocks, the
services it is built with - closes what it built on cleanup, and hands out the
service and the mocks through its methods (`test-placement.md`, The tester
object). From `pkg/tool/gobandd/unit/`:

```go
o := service_tester.New(t)
v := o.Service()
o.Alfa().SetPower(bandConstant.PowerOn, service_tester.RunningStates()...)
_, e := v.Power("alfa", constant.OperationShutdown, false)
```

A guarded service's tester shares one reporter between the guard and the
caller, so the events the test counts are the ones the daemon would send.

## Surface tests

A surface test builds the daemon from the option - the factory returning the
mock, `LitePath` a file in `t.TempDir()` - closes it on cleanup, and goes
through `Mount`, served (`served.md`). The daemon closes the mock it was handed
through the factory, so whatever the mock and the store hold before the daemon
starts goes in as seeded values, and a served test reading the store beside the
daemon opens its own connection on the option's `LitePath`. A pooled client's
factory answers per instance, so a pooled tester takes the instance names and
builds one mock per name. No test builds a surface over hand-wired services.

## How a double answers

A double answers as the client does: a value where the client returns one,
never `nil, nil`; an empty result for an unseeded query; absence the way the
daemon answers it. A double that replaces another keeps the old one's default
by seeding it.

A mock that only ever stands in would hide the client's own bugs, so each
success path also goes once through the real client against the served daemon.

One double plays one collaborator. A double handed to a peer and to its guard
at once makes every mis-wiring between them behave like the right one, and only
the served path proves that wiring.

When production gains a goroutine that reads a double - a guard's probe loop
over a mock, say - the double's switches become `atomic`, or a test flipping
one races.

A mock fails one method by its method value through `go:pkg/failure`
(`c.Fail(c.Search, e)`), and holds one until its context ends with
`c.Hold(c.Search)`: a method answering through `Wait(x)` then blocks and returns
its context's error, and `c.Entered(c.Search)` closes once it is reached, so a
test can close a worker mid-call
(`TestClosingClockCancelsPlateRefreshInFlight`).

A capability a test needs goes into the mock: a failure, a hold, a call log
through `Calls()`, or a scripted page, which
`go:pkg/browser/chromium/protocol/mock_protocol.Protocol` takes as a behaviour.
No type embeds a `mock_<face>` to add one: the wrapper's override drifts from
the mock it hides, and every test copying it copies the drift. `mock_embed`
holds it.

A mock whose `Close` only records owns nothing, so its `New()` takes no `t`
and registers no cleanup: a daemon handed it closes it as production closes a
client, and the record is what the test asserts; `unclosed_resource` asks no
owner to close it. A double holding a resource - a pipe, a socket, a server - is
built by one helper that closes it on cleanup. A client
too costly to build per test is shared behind a lease whose `Close` does
nothing, and closed in `TestMain` after `m.Run()`, as goqueryd's reranker is
(`go:pkg/tool/goqueryd/unit/shared_reranker.Lease`):

```go
func TestMain(m *testing.M) {
	code := m.Run()
	shared_reranker.Release()
	os.Exit(code)
}
```

A fleet's fixtures become the face's seeded data through one translator, proven
by loading every fixture back.

## Fake upstreams

A fake upstream - an HTTP server answering the client's real requests with
their content type - is for testing a client's own wire handling, in the
client's package; a browser-scraping client is tested through a page serving a
recorded fixture's HTML. That package's test also holds the client and its mock
to the face, both in one `[]face.Client`. A daemon client's coverage test
reflects on `face.Client` and checks it against the embedded spec (`GetSpec`),
failing on any operation the face lacks; a method name differs from its
operation only through an explicit mapping in the test.

A peer that only answers is `go:pkg/web/upstream_server` at the call site, and
the test reads what reached it through `Last()`, `LastBody()` and `Count()`. A
builder in the home's `<subject>_tester` takes the address and builds the
client against it. A peer that routes or keeps state is a `<peer>_server` of
its own (`test-placement.md`). The fake carries `WithObject()` only when its
client picks a decoder by `Content-Type` - generated OpenAPI clients and the
openai SDK refuse a plain-text answer. A refusal fake whose client reads errors
through `refusal.Reason` needs none, since that parses any body.
