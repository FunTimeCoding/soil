# Served Surfaces

How a test serves a daemon and talks to it over HTTP, and the guard battery
every guarded daemon runs. Read it before writing a test that goes through
`Mount`, or one that opens an HTTP connection.

A test that needs the daemon served starts the production `Mount` through
`generative/model_context_server` on a dynamic port, and talks to it through
the daemon's generated REST client on `s.Client()`, which parses typed
responses, so no test hand-rolls JSON getters.

The harness serves the daemon's own web option, as `Run` serves `&o.Web`.
`New(t, &o.Web, ...)` only configures: it writes the test token into the option,
and authentication with `WithAuthentication()`, before the daemon is built from
it, so a daemon reading its configuration in `New` sees what the mux serves
(`go:pkg/tool/gomaintlogd/unit/base.New`). `Mount(d)` then serves the daemon on
that option, and `Serve(setup)` serves a bare setup; anything that runs, the
listener's server and the authentication fake, starts there. A test without a
daemon hands `New` a fresh `option.New("")`. The harness closes a mounted daemon
after its own server, as `Run` defers the daemon's `Close` past the lifecycle's,
so no handler still serving reaches a closed store
(`TestModelContextServerClosesMountedDaemonAfterItself`); a base registers no
`Close` of its own for a daemon it mounts.

A base that builds its daemon on first use holds the option it builds once,
right after its `With…` options, and creates the harness on it in its own
`New`, so nothing can build the daemon first; its `Served()` mounts when
`Mounted()` says it has not, and a second serve panics
(`go:pkg/tool/goalertlogd/unit/base`). State the option reads is set through a
`With…` option, never changed after construction. A raw lifecycle server
(`system.FindUnusedPort`, `assert.Listen`) is only for testing the lifecycle
itself.

A served surface that production reaches over https is served the same way in
tests: `WithSecure(c)` serves the listener over TLS with a test certificate from
`go:pkg/web/certificate_tester.New`, its addresses answer `https`, and its pool
trusts the certificate's roots
(`TestModelContextServerSecureAnswersOverVerifiedConnection`). One certificate
per test stands in for an internal authority: every server in the test serves
it, and every client reaching them gets `WithTrust(c.Roots())`, the web option's
`Trust`, or - for a test of the environment path - the certificate's `Path` in
`AUTHORIZATION_TRUST_FILE`, so TLS is verified rather than skipped. Gate's test
base serves its issuer this way, and soil's `relying_server` its relying party
(`go:pkg/tool/gogated/unit/base.New`); a fake upstream takes
`go:pkg/web/upstream_server.WithSecure` instead.

A not-found answer through the daemon client can't tell a missing record from a
missing route, because the route's own 404 reads as `not_found` too. So the
double records what it was asked, and the test asserts the ask.

## HTTP clients

The production rule is `http-client.md`; this is the test side. A test talks
HTTP through a client it owns rather than `http.DefaultClient`,
`http.DefaultTransport` or `http.Get` and its siblings, and closes that
client's idle connections before the server stops. Go's transport may have
parked a connection it dialled and never used, which the server counts as new,
and `Shutdown` waits five seconds before treating a new connection as idle. The
tell is a test pinned at exactly 5.0 seconds, or 10 for two, in
`gotestsum tool slowest`: something it opened - a client session, a stream -
was still held when the server stopped.

Which client depends on the server:

| Server | Client |
|--------|--------|
| `generative/model_context_server` | its own clients, closed by its `Close` |
| a raw lifecycle server | a `stall_client.New().Build()` pool, closed first |
| an `httptest.Server` | its own `Client()`, closed by its `Close` |

On a raw lifecycle server, the pool's `Close` is deferred after the lifecycle's
`Close`, so it runs first. Helpers outside `model_context_server` take the
server itself, not a port or a URL. A change to a shared client's lifecycle
runs every consumer's suite under `-race`, since the goroutine that races it
lives in the consumer.

A test's request matches the side the code under test sits on. Code that sends
is reached through the requester: `Bytes` or `Notation` for an answer expected
to succeed, `Exchange` to read whatever status comes back, and
`HaltRedirects()` on the request to see a redirect itself rather than where it
leads. Code that receives - a handler, a request decorator - gets
`httptest.NewRequest`. A test whose subject is the client itself, such as the
stall pool's transports, uses it raw. On `model_context_server`,
`Requester(t)` carries the test token, `UnsignedRequester(t)` carries none,
and `Target(path)` builds a request for a path on the server.

## Guard battery

Every guarded daemon has `<path>/unit/guard_test.go`, in package `unit`. It
starts the production `Mount` on a dynamic port through
`generative/model_context_server` - with `WithAuthentication()` for a daemon
that authenticates its users, against an Entra fake started per test - and
asserts the whole authorization contract with the battery's methods, mirroring
what the mount serves:

| Method | Asserts |
|--------|---------|
| `VerifyBase` | health and version open; `route:/api/reachable` 401, then 204 |
| `VerifyGuarded(path)` | 401 bare, anything but 401 with the test token |
| `VerifyOpen(path)`, `VerifyOpenPost(path)` | an open route needs no authentication |
| `VerifyStatus(path, status)` | the exact status of a bare request |
| `VerifySession(path)` | a session page: 302 bare, 200 with the test token |
| `VerifyFreshSession(path)` | a page needing a recent authentication: 302 bare and with the test token, which never opens it |
| `VerifyLogin(t)` | the login route redirects and sets the authorization flow cookie |
| `VerifyModelContext` | 401 bare; with the token, tools are listed |
| `VerifyFavicon` | the favicon answers 200 with an SVG as `media:image/svg+xml` |

`VerifyBase` covers what every daemon serves: the token guard and the peer probe
route (`error-handling/infrastructure.md`, Peers), and `VerifyModelContext`
covers `route:/mcp` and `route:/sse`. There is one `VerifyGuarded` or
`VerifyOpen` per guarded route worth naming and per open mount, including the
dashboard root and live path of a web-carrying daemon. The other verbs accept
any status but 401, so a dead route passes them; where a route's existence needs
pinning, `VerifyStatus` does it. Every web surface asserts its favicon, since
`VerifyOpen` only shows a route needs no authentication. Session surfaces assert
their dashboard with `VerifySession`; a page whose handler reaches an external
client the battery can't serve, or a live stream that holds its headers, isn't
worth the wait.

For a session page whose answer depends on who is authenticated,
`SignedTarget(t, path)` builds a request as the test user (the server's `User`).
`Authenticate(t)` authenticates for real through the Entra fake and returns the
user cookie, for a daemon whose `Mount` registers an authentication hook.

The battery never calls a tool or REST handler, but every dependency still
enters as something callable: external API clients as their full mocks through
the option's factories, daemon-internal dependencies as empty constructions
such as `inventory.New()` or in-memory stores. Nothing is passed as nil, which
is what keeps nil checks out of the code downstream. The `nil_dependency`
analyzer holds this for `face` interfaces passed to a `New…` constructor, and a
genuinely optional dependency is set with a `With…` method. Daemons with a test
base run the guard test through it, over the real service with the mock
clients inside.
