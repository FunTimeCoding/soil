# HTTP Client

How outbound HTTP clients are built and who closes them. Read it before giving
code an HTTP client, or when goanalyze refuses a raw `http` call or literal.
Every client comes from `stall_client`, has exactly one owner and is closed by
it; nothing uses `http.DefaultClient` or a process-wide transport.

## Building

`stall_client.New()` is a builder, and `Build()` returns a `pool.Pool` that
owns one `*http.Transport` and hands out clients over it. From
`pkg/band/new.go`:

```go
p := stall_client.New().Untrusted().Build()

return &Client{
	requester: requester.New(locator.NewOrigin(address)).
		WithClient(p.ExchangeClient()).
		WithAuthorizer(digest.New(user, password)),
	pool: p,
}
```

| Builder | Does |
|---------|------|
| `Untrusted()` | accepts a certificate it cannot verify; still https |
| `Trust(roots)` | verifies TLS against these roots instead of the system's |
| `Long()` | waits 30 minutes for response headers instead of 30 seconds |
| `Timeout(d)` | bounds each whole request |
| `Traced()` | sends the Sentry trace along (`generated-api.md`) |
| `BasicAuth(u, p)`, `BearerAuth(token)` | adds the credentials |
| `Headers(h)` | sets static headers on every request, such as an MCP server's from `.mcp.json` |
| `Observe(o)` | records durations, `o` from the daemon's `Metric.Upstream` |
| `Verbose()` | logs each request and response, without the credentials |
| `Socket(path)` | dials a Unix socket instead of the network |
| `Browser()` | sends a Chrome TLS hello, over HTTP/1.1 |
| `Ping(send, wait)` | changes the HTTP/2 ping durations |

Three switches are also options, for a caller handing them to a client that
builds its own pool: `stall_client.WithTimeout(d)`, `WithLong()` and
`WithUntrusted()`, applied with `Apply(o...)`. Every daemon client's `New` and
`NewEnvironment` take them, so a caller bounds a slow peer or trusts a
self-signed one without a client of its own (`generated-api.md`, The daemon
client). Plain http is the locator's, not the pool's (`locator.md`).

Observe only a client with a fixed set of hosts, since the host is a label: a
client that follows arbitrary links would grow a series per site.

Every transport pings an HTTP/2 connection that has been silent for thirty
seconds, and closes it when the ping goes fifteen unanswered. Without that, a
silent connection stays in the pool and every later request multiplexed onto
it times out in turn (`TestStallClientDropsSilentConnection`).

The pool hands out three clients, all views over the one transport, which holds
the connections. `p.ExchangeClient()` is for a request answered by one response
and follows redirects. `p.ManualRedirectClient()` stops at the first redirect
and returns it, the Fetch standard's `manual` mode. `p.StreamClient()` is for a
response read as long as it lasts, such as an event stream: `WithTimeout` bounds
the other two and never a stream, which the transport's stall checks guard
instead (`TestStallClientStreamOutlivesTimeout`). An SDK that takes a base
round-tripper gets `p.ExchangeClient().Transport`, so the builder's switches
still apply. A static token goes through the SDK's own option where it has one,
as go-github's `WithAuthToken` does, which sends the token only to the API's own
origins (`TestTokenStaysWithGitHubAcrossRedirect`); `oauth2.Transport` sends it
to every host a redirect reaches. oauth2 is for tokens it fetches or refreshes,
and takes `p.ExchangeClient()` through the call's context, never at
construction.

An `oauth2.TokenSource` keeps the context it was built with and fetches every
later token with it, so a cached one never holds a caller's: the authorizer
caches the token and fetches a new one on the context of the call that needs
it (`TestClientCredentialsOutlivesFirstCaller`). A refresh that rotates the
refresh token is a write - the server has dropped the old token before the new
one is saved - so the refresh and its save run under
`context.WithoutCancel(x)` (`TestRefreshTokenFinishesRefreshItsCallerLeft`).
go-oidc's provider keeps only the HTTP client, so discovery runs on the
caller's context and the provider is cached. The authorization code exchange
is no such write: nothing it returns outlives the request, so it runs on the
request's context, and finishing it for a browser that has gone would only
spend the code.

A requester's `Bytes`, `Notation`, `NotationHeader`, `Send`, `Exchange` and
`Stream` take the call's context first, and a `request.Request` is data that
carries none, so a request built in a helper or kept as a template cannot
capture one. A write that has to finish passes `context.WithoutCancel(x)` at
the call. Retries wait out their delay on the same context, so a cancelled call
stops waiting at once (`TestCancelledCallStopsWaitingOutRetryDelay`), and one
cancelled while a retryable answer is in flight returns the cancellation, not
that answer - otherwise a peer's guard counts the 503 a hang-up left behind
(`TestCallCancelledBeforeRetryableAnswerArrivesReturnsCancellation`).

## Owning

Whoever builds a pool owns it and closes it; whoever is given a client leaves
it open.

A type that builds a client keeps the pool, or the type wrapping it, and its
`Close()` closes everything it built. A wrapper around a generated client builds
its pool in `New` and passes `p.ExchangeClient()` through `WithHTTPClient`. A
function that would hand out a bare generated or SDK client takes an
`*http.Client` from its caller instead, so the caller owns it.

A requester owns the pool `requester.New` builds, or one handed over with
`WithPool(stall_client.New()....Build())`, and closes it in `Close`; a client
given with `WithClient(p.ExchangeClient())` is borrowed, and its pool's owner
closes it. A pool built inline and dropped,
`stall_client.New().Build().Client()`, can never be closed.

A daemon's outermost owner is the daemon itself, which builds the clients from
factories on the option; `Run` builds the daemon and defers its `Close()`
(`service-tool/daemon.md`, The daemon). A command-line tool's `main` builds
its clients and defers their `Close()`, and a one-shot function owns a local
pool for the length of its call.

Closing drops idle connections only, so a client closed twice, or used after
`Close`, dials again.

## Exceptions

- `generative/model_context_client`, a test client, wraps the transport a test
  server hands it in `go:pkg/web/header_transport` for the test token and a
  session's header, since that transport is the test server's and not a pool
  of its own; everywhere else the same headers go through `Headers(h)`. Both
  it and `gomcp` connect through `go:pkg/generative/model_context_session/Open`,
  which takes the caller's client: the MCP SDK's streamable transport takes no
  static header of its own.
- gokubernetesd's port-forward and exec use client-go's SPDY transport, built
  from `rest.Config`.
- A test that needs a transport the builder can't express, such as a failing
  dialer, marks its literal `goanalyze:ignore restricted_literal`.

Test servers own their clients too (`testing/served.md`).
