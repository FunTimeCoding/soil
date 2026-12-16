# External API error handling

How a daemon wrapping an external API answers upstream errors nobody has
classified yet, and how they get classified. Read it before writing a client
for an upstream, or when a new upstream error turns up in Sentry.

## Until an error is classified

An error nobody has classified yet is reported to Sentry and answered 500 with
`ErrorResponse`, its own text as the message. The status is for the caller and
the report is for us - two separate questions (`README.md`, Answering an
error). An error stops being reported only by being classified, once Sentry
has shown what it is; skipping the report would hide it before anyone knows
what it means.

The upstream's message is extracted where the error is made, so surfaces don't
parse upstream bodies. A requester client reads it with `refusal.Reason`, and a
library client converts the library's error into `detail_error.Detail`. When an
upstream answers with an opaque body or an HTML error page, its status line is
the whole message.

## Shared error classes

Before inventing a sentinel, use a class from `pkg/errors`. Each package has
`New` or `Format`, and `Is`.

| Class | When |
|-------|------|
| `not_found` | a lookup missed - `New(kind, identifier)` |
| `ambiguous` | a lookup for exactly one found several |
| `conflict` | the state is taken: live, in use, queued - `Exists(kind, id)` |
| `forbidden` | refused by how the daemon runs: a write without `--arm` |
| `validation` | the caller's request is wrong |
| `not_selected` | a required session selection is missing |
| `not_configured` | the deployment lacks what the operation needs |
| `unreachable` | a backing dependency is down or not connected |
| `unavailable` | a peer guard's answer while its peer is down |
| `reported` | a peer daemon's failure it already reported |
| `remediable` | the call fails until a named fix is made |
| `timeout` | waiting ran out; also matches `context.DeadlineExceeded` |
| `dropped` | the answer broke off mid-way, or a peer shutting down closed the connection under it |
| `unexpected` | an upstream surprise, `"<subject> status: %d"` |
| `unreadable_body` | a response body that failed to read |

Some boundaries need care. An empty list is not a miss - it answers empty -
and zero matches for an exactly-one lookup is `not_found`, not `ambiguous`.
Upstream data failing our own checks is not `validation`, since it isn't the
caller's mistake. `not_selected` carries a message saying how to select.
`dropped` is retried like a timeout on idempotent requests. An upstream's own
well-formed error message is neither `unexpected` nor `unreadable_body`; pass
it through.

A client maps its upstream's 503 to `unavailable`, whose reporting the class
table settles (`README.md`, Answering an error).
`reported` comes from `refusal.New` when a peer daemon's body carries an
`event_identifier`, and is never reported a second time - but an empty
identifier means nothing reached Sentry, and the caller still reports.
`remediable` is built with `Wrap(e, remedy, sentence)` at the lowest layer
that can name the fix, or `Format(remedy, ...)` where there is no single
cause; `Remedy(e)` answers the fix's stable name, and between daemons it
travels as a 409 with a `remedy` field.

Multi-instance daemons resolve their instance through
`go:pkg/inventory.Resolve`, which produces `not_found`, `not_selected` and
`not_configured`. Session-scoped choices are held by
`go:pkg/generative/model_context/selection`; a context without a session is a
broken invariant, not a class.

## Package errors and messages

A condition whose message never varies is a sentinel made with `errors.New` and
matched with `errors.Is`. A message that needs the instance - which resource,
which identifier - is a typed error, and its package offers an `Is` function
in the `os.IsNotExist` shape instead of a sentinel variable. When a sentinel
moves to a shared class, every branch testing it moves in the same change, or
the branch left behind falls through to a reported 500.

A message reads `"subject condition: identifier"`, such as
`"machine not found: 123"`, built where the lookup happened. A wrap label is
`"verb noun: %w"`, such as `"list tabs: %w"`, without "failed to" - the error
already says it failed.

## Translate at the boundary

A driver's or library's own sentinel - `gorm.ErrRecordNotFound`, a Kubernetes
`IsNotFound` - becomes its shared class in the store or client method that
knows what it was looking for, and so does an update that affected zero rows.
Surfaces only ever see shared classes. Clients return classified errors, and a
`recover` stays only around a dependency that still panics.

A write whose confirmation timed out may have happened, so it answers a
reported fault asking the caller to check before retrying - a blind retry can
repeat it. A create that can't find its new identifier answers the same.

A client classifies from the response status at its lowest layer rather than
from a library's decoded error, because a proxy's HTML 503 decodes to nothing.
`refusal.Table` holds the default rows; the requester takes extra rows through
`WithStatus`, and a library client applies `refusal.Status`, or
`refusal.NewTable().Override(...).Classify` with its own rows, at each call.

A 401 or 403 means our own credential was refused, which is a reported fault
rather than `forbidden` - unless the client knows its upstream's 403 is about
a resource the caller chose, and sets that row. A default row the upstream
contradicts comes off with `Without`: Prometheus answers 503 for a query
timeout as well as while starting, and 404 only for a path we wrote. A body
that changes what a status means is read by the client's `WithRefusal` hook.
Our own daemons are read through `refusal.NewDaemonTable`, where 400 and 422
are `validation` and 403 is `forbidden`.

A transport failure returns the `connection.Failure` that `connection.Classify`
builds, so the guard, Sentry and the surface all read the same kind and host.
An upstream with no daemon of ours in front of it gets a `Reachable` of its
own: one cheap authenticated call, proving the token as well as the host.

## Checking what an upstream answers

A class is mapped from evidence, not a guess: the upstream's source at the
deployed version, a call through the deployed tool or with the daemon's own
credentials, or an example with synthetic values (`../example.md`). A
closed-source upstream is probed live with harmless requests. The same answer
can mean different things:

- A 400 that is the caller's mistake on one call gets a row on that request
  only (`request.WithStatus`), as Habitica's allocate does; a status only the
  caller can cause gets the row for every call, as LinkAce's 400 and 422 do.
- OPNsense answers a failed save the same everywhere: on set it means an
  unknown identifier (`not_found`), on add our own malformed request
  (`unexpected`).
- LinkAce answers a note for an unknown link with the 403 a token without
  rights would get, so its client looks the link up first.
- An upstream in our own tree that answers imprecisely is fixed at its source,
  such as the iTerm bridge in `graft/py/iterm_bridge`.
