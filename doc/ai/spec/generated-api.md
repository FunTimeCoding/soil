---
base: pkg/tool/gonetboxd
---

# Generated API

How a daemon serves REST through `oapi-codegen`'s strict server, and the one
client everything uses to reach it. Read it before adding an operation, a
client method or an OpenAPI schema. `pkg/tool/gonetboxd/` is the example:
`generated/`, `server/`, `client/` and `daemon/mount.go`.

## Generation

The OpenAPI spec, `generated/server/openapi.yaml`, is written by hand.
`generated/server/` and `generated/client/` each hold a `config.yaml`, copied
from the example, and the generated `generated.go`, which nobody edits. After
changing a spec, run `task generate`; a new daemon adds its two `oapi-codegen`
lines to the `generate` task in `taskfile.yaml`. The lint tools skip generated
files on their own.

A vendor's client is the other kind: generated from a spec someone else
publishes, with openapi-generator rather than `oapi-codegen`, by its own
`generate-<vendor>` task. `pkg/netbox/generated/client` comes from NetBox's
spec at the release the instance runs, reshaped first by `gonetbox schema`;
the spec is fetched per run and never committed, the generated code is.

## The server

`server/` holds a plain struct, with nothing embedded, carrying the services
its operations call: one `*service.Service`, or one field per `<noun>.Service`.
It doesn't hold the daemon (`service-tool/daemon.md`, Services).

Each operation has its own file and implements the generated
`StrictServerInterface` method: a typed request comes in and a typed response
goes out, with no `http.ResponseWriter` in sight. Shapes shared with MCP come
from `convert/`.

## The daemon client

A daemon reached over REST has exactly one client, in `client/`, and its
command-line tool, other daemons and tests (through `client/mock_client`) all
use it. A daemon reached only over MCP, the web or OIDC has none. A command
that calls the generated client directly, or a wrapper relaying raw bodies,
would be a second client, so neither is written. The client toward an
upstream API is a different thing (`service-tool/client.md`).

`client.Client` wraps the generated client and a requester on a pool it owns and
closes, along with the authorizer it was handed. `New(locator, authorizer,
o ...stall_client.Option)` builds it - a token is `bearer.New(token)`, and the
options bound or trust the transport (`http-client.md`, Building), which
goaudit's `closed_client_options` holds - and `NewEnvironment(o...)` reads
`GO<TOOL>_HOST`, `_PORT` and `_INSECURE` through `locator.Environment` and hands
it `authorizer.Environment(<_TOKEN variable>, <tool identity name>)`: the token
when set, else the caller's own gate client, else a sign-in kept by
`gogate login`, so a deployment chooses by the credential it carries and one
without gate keeps its token (`go:pkg/tool/gonetboxd/client.NewEnvironment`);
with none, it exits naming the token first. A caller holding an optional client
switches it on by the peer's host or port, never its token, which a gate
deployment does not carry. Its interface is `face.Client`: the operations,
`face.Reachable` and `Close`. The pool is built `Traced()`, so a call made
inside a request carries its Sentry trace to the peer. A client toward an
upstream API stays untraced, because the trace headers carry our release and
trace identifiers.

Each operation calls the `…WithResponse` method and returns typed values and a
classified error. The plain generated method fails only on transport, so a 500
would arrive looking like an answer; the operation instead checks for the
status it expects and turns every other into an error with
`go:pkg/web/refusal/New`. From `pkg/tool/gonetboxd/client/list_cables.go`:

```go
func (c *Client) ListCables(x context.Context) ([]*client.Cable, error) {
    r, e := c.client.ListCablesWithResponse(x)

    if e != nil {
        return nil, e
    }

    if r.JSON200 == nil {
        return nil, refusal.New("list cables", r.HTTPResponse, r.Body)
    }

    return *r.JSON200, nil
}
```

A status the caller treats differently, such as a 404 meaning "nothing yet",
is matched before the refusal. An operation answering 204 returns only the
error. A non-JSON answer, such as a YAML body declared as a string, reads the
raw body, because the typed response decodes by content type and would fail.

`Reachable` asks `route:/api/reachable` once through
`go:pkg/web/reachable_probe/Probe`, without retrying, so a guard sees an
outage at once.

The command-line tool prints an operation's result with
`t.EmitValue(value, error)`, or `t.EmitDone(error)` for a 204; what a result
looks like printed is `entrypoint.md`, Exits.

## Mounting

`<path>/server/new.go` builds the REST surface: the strict handler wrapped in
`web.RecordingMiddleware` on the recorder `New` takes, built on a fresh mux
through `HandlerFromMux` and kept as `interfaceTree`, which the server's
`Mount(g)` token-mounts at `route:/api/` (`webConstant.InterfacePath`). The
daemon builds it in its `New` and its `Mount(g)` mounts it beside MCP and the
web on the same mux (`service-tool/daemon.md`, Surfaces).

Every route the daemon serves goes through `Mount`, and the routes a spec
defines are registered by `HandlerFromMux`, not by hand. A route registered in
the `run.go` callback would escape both the guard and the guard battery
(`testing/served.md`).

## OpenAPI spec patterns

Every spec defines two error schemas, inline on each operation: `Error`
(`error`, `class`, `remedy`) and `ErrorResponse` (`error`, `event_identifier`).
They are inline rather than under `components/responses/`, which generates
embedded structs instead of type aliases. Which status takes which schema is the
error's class (`error-handling/README.md`, Answering an error).

`Error` is one contract across every daemon, so it is one Go type: the schema
maps onto `go:pkg/web/error_response.Error` through `x-go-type` and
`x-go-type-import`, and the generator answers with an alias,
`type Error = error_response.Error`, which every `…JSONResponse` over it
converts from. Each spec still declares the three fields, since the document
describes the wire; gonetboxd's schema is the one to copy, and goaudit's
`unshared_error_schema` flags a spec whose `Error` does not map
(`TestUnsharedErrorSchemaFlagged`).

Every non-2xx response has a body. The 400s the framework produces while
binding a request aren't documented, since the framework owns them.

Paths are unversioned, `route:/api/<resource>`, because these APIs roll
forward rather than keep old versions.

Properties and query parameters are snake case, as columns and MCP arguments
are, so one concept keeps one spelling on every surface: `last_prompt_time` in
the store, the REST body and the tool argument alike.

An optional array of objects declares its items `nullable: true` with an
`allOf` around the `$ref`, which generates `*[]*Type` to match the pointer
convention in `convert/`. A root-level `additionalProperties: true` breaks
strict-server marshaling, so extra fields go in a `fields` sub-object.
