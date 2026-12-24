# Error Handling

How errors are handled and answered across soil's code. Read it before writing
any code that can fail; the leaves at the end cover each surface and boundary.

## Principle

Errors panic by default, and a recovery layer catches them:
`errors.Panic(s.store.Save(record))`. Code that a recovery layer covers -
web handlers, workers, route handlers - writes no `if e != nil` and doesn't
return the error up. This departs from idiomatic Go, where nearly everything
returns `(T, error)`, and from the habit of threading errors up the stack; when
in doubt, `errors.Panic`. Variable names for errors are in
`../naming/local-variables.md`.

Closing follows the same posture. Use `errors.PanicClose`; `LogClose` in a loop
or where a failure is uncertain; and `LogReclose` for a value handed to
something that may already have closed it, such as a body given to a request or
a listener a server shuts down.

## Recovery layers

Four layers catch what panics. `main`'s deferred flush catches the whole
program (`entrypoint.md`, The instrument). The server's recovery middleware
turns a handler panic into a reported 500 (`infrastructure.md`). The MCP server
builder recovers every tool and answers with an error the model can read
(`mcp.md`, Panics). A worker runs each iteration through `recovery.Recovery`,
which reports the panic and keeps the loop going.

The reporter is always there - a daemon's is required at startup, and the
optional one does nothing without a locator - so code never checks it for nil.

## Returning an error

Return the error instead of panicking in two cases. The first is when the
failure changes what happens next: a job worker whose status update fails
skips that job, so the caller needs the error to act on. The second is when
callers in different contexts answer it differently: a function used by a web
handler, which panics, and by an MCP tool, which answers by class, returns
`error` and lets each caller decide. Both callers abort; only the surfacing
differs.

## Answering an error

A surface answering a caller - a REST route, an MCP tool - asks three separate
questions of an error. Whose move is it: fix the request, accept that nothing
is there, see what already is, retry later, or wait while we look? Do we need
to look: a caller's mistake is not ours, nor a failure something else already
reported, and everything else is reported to Sentry, the anomaly channel. What
can we honestly say: the error's own text, after the failing step when the
caller can't infer it, and no guessed cause.

The error's class answers the first two:

| Class | REST | Sentry |
|-------|------|--------|
| `remediable` | 409 `Error` with `remedy` | no - the remedy says who acts |
| `validation`, `ambiguous`, `not_selected` | 400 `Error` | no |
| `not_found` | 404 `Error` | no |
| `conflict` | 409 `Error` | no |
| `forbidden` | 403 `Error` | no |
| `unavailable` | 503 `Error` | no - the guard reported it |
| `reported` | 502 `Error` | no - the peer reported it |
| `caller_left` | 499 `Error` | no - nobody is left to read it |
| `unreachable`, `timeout`, `dropped` | 503 `ErrorResponse` | yes |
| `not_configured` | 500 `ErrorResponse` | yes |
| anything else | 500 `ErrorResponse` | yes |

A client answer's `Error` also names its class, so a peer reading it rebuilds
the class rather than guessing from a status code three classes share
(`rest.md`, Schemas).

MCP answers every class as a tool failure, reported where the Sentry column
says yes. A reported answer carries `ErrorResponse` with its event identifier,
an unreported one `Error`, and nothing reported is also logged. The table is
code - `Answers` in `go:pkg/errors/constant`, with `UnclassifiedAnswer` as its
last row, read through
`go:pkg/errors/classify` (`Class`, `Answer`, `Reportable`, `Message`,
`Capture`) - and both surfaces (`mcp.md`, `rest.md`) and the `error_answer`
analyzer read it.

The message is `context: error`, or the error alone. The context names a step
the caller can't infer, such as which of several writes failed; the tool's own
name is not one.

On REST, a quiet class reaching the 500 is an operation missing its branch. It
is reported as `missing <class> branch: <error>` rather than logged.

A caller with no guard in front reports an `unavailable` or a transport
failure, since nobody else will. One that keeps arriving names a call path that
wants a guard (`infrastructure.md`, Peers).

Who wrote the request decides whose move a refusal is. A refusal of what the
daemon composed - its own SQL, a protocol message it built - is ours and
reported, whatever status the peer chose. A refusal of what the caller wrote is
theirs and answers quietly. A client whose calls only sometimes carry the
caller's input classifies per request (`external-api.md`, Translate at the
boundary).

## Classifying

Every error starts in the last row and moves up only once it has been seen
enough to know what it means: by a shared class from `pkg/errors`
(`external-api.md`, Shared error classes), or for a one-off type by answering
`Expected() true` (`classify/face.Expected`), which `classify.Reportable`
honours.

`remediable` is for a failure that names its fix while the peer is healthy - a
tab asleep until brought forward, an authorization expired until renewed. The
lowest layer that can name the fix wraps the cause, and the layers above pass
it on unchanged; `classify.Class` tries `remediable` first, and a guard doesn't
count it as an outage. A layer wraps only what it can name: a timeout it can't
explain stays a timeout. `Expected() true` remains for what is expected and has
no remedy, such as a caller that left, or a package that does not load while
its files, or those of a package it imports from the working trees, are still
changing (`go:pkg/errors/load_failure`).

## An answer it cannot give

A lookup that can't read what came back returns the failure, not the value
that means "nothing there", because absent and broken must not look alike.

A check that can't see a class says so, and where it can't answer, it refuses
rather than return the value meaning success. A warning in one field doesn't
cancel a success-shaped value in the next, because the reader reads for the
answer.

## Leaves

- `mcp.md` - answering on MCP, `response.Fail` for request parsing,
  `detail_error`
- `rest.md` - strict server schemas, the 4xx body, answering on REST
- `external-api.md` - the default posture, the shared classes, translating at
  the client boundary, message format
- `infrastructure.md` - stores, workers and web handlers, peers, held
  connections, Sentry context, external processes
