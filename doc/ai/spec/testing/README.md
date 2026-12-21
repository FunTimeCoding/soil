# Testing Spec

How tests are written here: what they assert, how they are named, and where
behaviour gets tested. Read it before writing a test. Where test files live is
`test-placement.md`, and the leaves go deeper:

- `double.md` - mock clients, how a double answers, fake upstreams
- `served.md` - served surfaces, HTTP clients in tests, the guard battery
- `outage.md` - peer guard outage tables and what proves a guard

## Philosophy

Tests are silent on success and loud on failure: no progress or success logs,
`t.Fatalf` for setup that must work and `t.Errorf` for a failed check. Every
assertion goes through `pkg/assert`, with the argument order
`(t, expected, actual)`; the `forbidden_import` analyzer refuses testify. A test
either works or blows up, so test helpers panic rather than return errors and
hand back only the values that succeeded.

A nil check goes through its helper, never a comparison inside `assert.True`.
An error expected nil takes `assert.NoError`, one expected present
`assert.Error`; anything else takes `assert.Nil` or `assert.NotNil`, a concrete
error type included, since its nil pointer is a non-nil error to the error
helpers. A value read after its check takes `assert.FatalNotNil`, so a failure
stops the test instead of panicking on the next line. The `nil_assertion`
analyzer holds all four.

A change to logic is proven by breaking the logic it changed - mutation testing
aimed at the change, not the whole suite. Break what the change decided, such
as an order, a threshold, a filter, a branch or an error path, and see that
some test fails; logging, pass-throughs and moved code are left alone. `gobreak`
runs the breaks through `go test -overlay` without touching the tree. A break
the tests survive names a branch no test reaches, or code nothing needs.

Splitting a type turns wiring it held implicitly into constructor arguments
that can be handed over wrong - a mistake the tests written before the split
couldn't have made - so each new hand-off gets broken once.

A filter test keeps one row, drops one row, and counts the rows directly. A
filter that drops everything passes a test that only asserts the drop, and a
read that deletes what it filters would hide a missing cleanup.

## Test names

A test name states the subject and what holds of it - the thing under test
first, then its outcome in plain software words: `TestNpxBlocked`,
`TestGitReadersAllowed`, `TestRunFailsOnUnknownExpect`. It has no articles
(`test_article` flags them), no `Is` or `Are`, and no verbs that give code a
voice or a mind, such as answers, refuses, says, keeps or sees.

A name is cut down to what tells it apart from its neighbours:
`TestOpenAIServerListingModelsReachable` beside
`TestUnauthorizedOpenAIServerUnreachable`. Two tests of one behaviour at
different layers carry the layer. Prepositions stay where they carry meaning,
and `preposition_name` doesn't read test names.

## Service first

Behaviour is tested where it lives: the service, called directly. A surface -
an MCP tool, a REST route, a web handler - parses its input, calls the service
and maps the error, so a test through the surface repeats what the service test
already holds. A surface earns a test only for what it alone decides: an error
it classifies differently, a parse no other surface shares, a form round-trip a
reader wouldn't notice breaking. Logic two surfaces share moves into the
service, where one test covers both. The guard battery is the standing
exception, because the authorization contract belongs to the mount, not the
service.

## Store tests

Gorm stores test against in-memory sqlite:

```go
m := lite.NewMemory()
t.Cleanup(func() { relational.CloseMapper(m) })
migrate.AutoMigrate(m)
s := store.New(m)
```

The store borrows the mapper, so the test closes it, as the daemon does in
production (`database.md`). Raw `go:database/sql` stores use
`store.New(connection.NewMemory())` the same way. A test uses the file openers
with `t.TempDir()` only when it needs a real file on disk.

## Poll cycles

A worker's tick is tested by calling `Poll(t.Context())` directly, with no
goroutine or ticker; a tick cut short is tested by polling with a cancelled
context, not by closing the worker (`TestCancelledTickReportsNothing`). From
`pkg/tool/goatlasd/unit/source_observer_poll_test.go`:

```go
r := memory.New()
w := source_observer.New(
	v.Service.Collect,
	constant.FixtureInterval,
	logger.New(context.Background()),
	metric.New(prometheus.NewRegistry()),
	r,
)
defer w.Close()
w.Poll(t.Context())
assert.Count(t, 0, r.Events())
```
