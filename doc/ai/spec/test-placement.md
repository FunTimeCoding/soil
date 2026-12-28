# Test Placement Spec

Where test files and their helpers live, and how a tester is shaped. Read it
before writing a test or a test helper. Testing patterns are in `testing/`, and
fixture layout in `fixture.md`.

## Homes

Every test file lives in a `<path>/unit/` or `<path>/integration/` directory
directly under a domain root - `pkg/<domain>/`, `pkg/tool/<name>/`, or the
repository's equivalent. Source packages hold no `_test.go` files, and
goaudit's `misplaced_test` flags one that turns up; analyzer
`<path>/testdata/` trees are fixtures, not tests. A subsystem's tests
consolidate up into its root's homes, so each domain builds one test binary
instead of one per package - which also means a single in-package test left
behind costs a whole binary again.

A home holds only `_test.go` files, each with at least one test. Whatever they
share lives in a helper package; goaudit's `stray_helper` flags anything
else.

## The line

`<path>/unit/` is in-process: in-memory sqlite, fixture-file parsers, HTTP
servers on a dynamic port. A daemon's whole mounted surface - REST, MCP, the
web, the guard battery - runs in-process, so its tests are unit tests too.

`<path>/integration/` is for tests that cross a process boundary or need the
environment: shelling out, services, credentials, a display. Loading code with
`go/packages` runs `go list`, so analyzer and source-tool tests are
integration tests. They sit in a subpackage named for what they reach, such as
`toolchain`, `repository` or `postgres`, or in the root package when the whole
domain is what they reach; analyzer tests keep their `<path>/testdata/` beside
them.

An integration test that depends on its environment carries a build tag naming
it (`local`, `ci`, `browser`, `postgres`), and a hermetic one runs untagged.
`task test` passes only `local`, so choosing any other tag means only an
explicit run will notice the test failing.

## Black-box tests

Unit tests are `package unit` and use only the public API. When a test needs
more than that, change the code rather than the boundary, in this order:

1. Use an existing accessor.
2. Export the symbol, or add the missing constructor.
3. Compare whole structs over the exported surface with `assert.Exported`.
4. Move test-only fixtures from package source to the test home. Fixture
   constants go to the domain's `<path>/constant/` with a `Fixture` prefix, or
   into `sample.go` for data blobs.

A `struct_literal` finding on a test literal means the type needs a
constructor, so the fix is the constructor, not a suppression. Expected values
in asserts stay literals rather than constants. An assert helper takes the
expected value first, right after `t`, and when it checks several fields the
expected side is one typed struct owned by the tester package. A file named
`constant_test.go` holds only constant value assertions, the usage anchors.

## Naming

A test file is its subpackage path joined with underscores, plus the concept:
`store_get_document_test.go`. Root-package tests use the bare concept. One file
holds one concept's tests, its test functions sharing it. When
consolidating makes two names collide, the moving side is renamed for what it
observes - an MCP `TestGetNodeNotFound` beside a REST one becomes
`TestGetNodeToolReportsNotFound` - rather than given a mechanical prefix.

## Helper packages

Every helper lives in a named package, even one with a single caller, and not
in a `_test.go`. Before writing one, look for production API that already does
the job (`locator.NewOrigin`) and for a helper package already playing the
role. Helpers are named for their role:

| Package | Role |
|---------|------|
| `<subject>_tester` | builds the subject, or asserts on what it produces |
| `<peer>_server` | a fake network peer: type `Server`, `New(t, ...)` |
| `mock_<face>` | implements a client's whole face (`testing/double.md`) |
| `<behaviour>_<role>` | a stand-in for one small interface no mock serves, like `failing_writer` |
| `base` | builds the daemon stack |
| `command_tester` | runs a command-line tool's commands |

A `<peer>_server` has accessors for what it received, and `command_tester` runs
over `go:pkg/terminal/terminal_tester.Runner`. A `fake_` prefix says nothing the
role doesn't, so it isn't used.

Where a helper lives follows who uses it. One domain's helpers live in its
`<path>/unit/<name>/`. Helpers only integration tests use live in
`<path>/integration/<name>/`, and may wrap a unit sibling of the same name
(`go:pkg/tool/goqueryd/integration/store_tester`). Helpers other domains use
live beside the package they stand for, such as `pkg/web/upstream_server` or
`pkg/web/authorization/authorization_tester`. A mock likewise lives beside the
implementation it stands in for
(`go:pkg/tool/goqueryd/external/cross_encoder/mock_reranker`), or in
`<path>/unit/` when its face is the consumer's own slice of another's client;
never under `<path>/face/`, which holds contracts only. Setup constructors
compile untagged and only test files carry tags, unless the package under test
itself builds only under the tag.

## The tester object

Every `_tester` package and `base` hands out an object holding `t`, even when
it has a single function, so one shape reads across homes
(`go:pkg/tool/gobandd/unit/service_tester`). The `tester_function`,
`tester_receiver` and `type_receiver` analyzers hold that shape.

`New(t, o ...Option)` builds the default parts, and a test swaps one with a
`With…` option; a part every caller names stays positional. From gobandd's
`service_tester`:

```go
func New(
	t *testing.T,
	o ...Option,
) *Tester {
	t.Helper()
	result := &Tester{Reporter: memory.New(), t: t}
	WithInstances("alfa")(result)

	for _, f := range o {
		f(result)
	}

	return result
}
```

Helpers that need
`t` are methods of the tester and take no `t` themselves, and a fixture is
named for what it prepares - `New(t).Store()`, not `NewStore(t)`. A fixture
that fills one of the tester's parts is a method; one the subject reads as it
starts is an option.

Parts are exported fields for reading and driving the fake, not for
configuring it. `Service()` and `Daemon()` build on their first call and return
that instance afterwards. `base` holds the daemon stack: wrappers over the
stack fold into it, `client_tester` and `outage_server` build on it, and a
second object with methods keeps its own package.

When every caller only fails on a method's error, the method fails the test
itself and returns the value alone
(`go:pkg/tool/goclauded/unit/store_tester.Tester.Announce`). Accessors name what
the test wants and fail when it is absent, like `s.Last()`, rather than
handing out a slice to index. A multi-instance home builds one mock per name
with `WithInstances` (`go:pkg/tool/goproxmoxd/unit/service_tester`).

A test calls a tester inline: `markup_tester.New(t).AssertCount(…)`. A
function that uses one twice holds it in a local named for the package's noun,
as in `markup := markup_tester.New(t)` (`naming/local-variables.md`), and its
`t.Run` subtests build their own from their own `t`.

## Other

A test package can import a package with its own name without an alias. Paths
in tests anchor with `git.FindDirectory` or `fixture.Path` rather than walking
up parent directories, so moving a test between depths doesn't break them.

## Checking the line

A misplaced test runs the same either way, so placement drifts silently. Two
checks find it. Untagged tests under `<path>/integration/` must launch a
process or load code:

    find pkg -path '*/integration/*' -name '*_test.go' -not -path '*/testdata/*' -exec grep -L '^//go:build' {} +

Unit tests that cross the line fail with an empty `PATH`:

    go test -count=1 -json -exec '/usr/bin/env PATH=/nonexistent' $(go list ./... | grep '/unit$')

Read the second as passes against a normal run, not as failures: a panic ends
its binary and hides every later test. A program started by absolute path
doesn't show up either way.
