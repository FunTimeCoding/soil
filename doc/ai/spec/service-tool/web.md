---
base: pkg/tool/goatlassiand
---

# HTML Web Package

How a service tool serves HTML pages with gomponents. Read it before adding a
page, a form or a web surface to a daemon.

The routes live under `web/` rather than `server/`. `web/` holds the `Server`,
with its services and a view, its `New`, `Mount` and `Recovery`, and the
embedded favicon. Handlers stay methods on that one `Server`: each fetches
through a service and hands the result to a page package, `<page>_page`, which
only renders. A handler is named after its route (`dashboard()`,
`addSubmit()`) and a builder after what it produces (`addForm()`), so the two
never collide.

## Routes and guarding

`Mount()` registers every route through the `guard.Mux` verbs with method
values: `g.Open(route.Get("/alerts"), s.alerts)`. Protected pages register with
`g.Session`, which puts the authenticated user on the request (`guard.User`, its
`sub` as `guard.Subject`).

Authentication is in the guard before `Mount` runs: with `Authorization` set,
`o.Web.Guard` installs the session check of `pkg/web/authorization/client` and
opens the login routes. A service whose session check differs, like
gogated's admin check, calls `g.WithSession` itself. A daemon that keeps who
authenticated registers the hook in its own `Mount`, beside its surfaces:
`g.Authenticated(d.knownUsers.Record)` over `pkg/web/authorization/known_user`'s
store, which the daemon owns, so no surface touches a store.

A session route also accepts a bearer, in the `Authorization` header only and
never in a cookie or a query string: the service token, which carries no user,
or gogated's access token, which carries its principal (`guard.Principal`) and
is verified wherever `AUTHORIZATION_ISSUER` is set.

## Recovery

A web service wires the layout-aware recovery instead of the generic one:
`Run` passes `d.Recovery(r)` to `WithMiddleware`, the daemon delegating to its
web and the web to `view.Recovery`. A panic then renders into the page layout,
as a notification item with the Sentry event ID or a fragment for an HTMX
request, rather than a plain-text 500.

## Form Errors

A validation error is not a panic. A full-page form answers its submit through
`view.AnswerForm` (or `AnswerIdentifiedForm` for a page holding several
forms): a quiet class bounces back through `form.Redirect` with the message
and the submitted values, and a fault renders the error page and is reported,
so a broken peer never reads as a refusal. A handler that decides a refusal
itself, such as a field it cannot parse, hands `AnswerForm` a `validation` or
`conflict` error with the message rather than a string, and a page whose
HTMX swap renders its own fragment keeps that branch but answers the full-page
submit through `AnswerForm`.
goanalyze's `restricted_call` keeps `form.Redirect` and
`form.IdentifierRedirect` to the view. The page renders `form.ErrorText`
as a `layout.Alert` above the repopulated form. An
HTMX-swapped form re-renders with the alert inside the swap target. The
mapping from sentinel to message stays in the service, next to the sentinel.

## View and Layout

Shared web parts live in `pkg/web/`: `layout`, `view`, `component` with one
package per part, `palette`, `constant` for the CSS palette, `style_sheet` for
parsing a stylesheet in tests and tools, and `markup_tester` for selector
asserts. Components are styled by classes rather than inline styles, so a
daemon's own stylesheet can override them.

`New` builds the view over `layout.New(identity, theme, favicon)` with the
daemon's style and navigation items. The favicon is an SVG from
`pkg/web/service_icon`, one per daemon, whose two gradient stops are its
colours; a downstream repository has its own icons in a package of the same
name. A new icon comes from a set whose licence allows changing and publishing
it, and the licence text is stored beside the icons. Page titles and paths are
constants that both the items and the handlers use. Handlers call the view
directly, `RenderPage`, or `RenderFragment` behind `IsExtendedRequest`, with no
wrappers of their own. The identity's name links to `/`, so the root takes no
navigation item.

The layout writes the shared component style ahead of the daemon's own. Its
command palette lists the navigation items, `WithCommands` adds the rest, and a
signed session also gets Log out; a layout with neither, like gogated's
login pages, has no palette. `s.view.Mount(g)` serves the favicon open and
the palette behind authentication when the guard has a session.

`WithSummary` adds a dot-separated status strip, and `WithLiveEndpoint`
connects `main` to a server-sent events route through which the strip
updates (`layout.SummaryStripContent`, event `constant.LayoutSummaryStrip`).
A stream never goes idle, so the lifecycle server tells it the server is
stopping (`go:pkg/web/stopping`, fired by `RegisterOnShutdown`) and
`layout.HandleServerSideEvent` and `layout.HandleRequestServerSideEvent` end on
it: shutdown waits for the stream to return rather than forcing it closed after
its timeout, and the daemon closes its store only once nothing renders from it
(`TestShutdownEndsOpenPlainStreamBeforeReturning`,
`TestShutdownEndsOpenStreamBeforeReturning`). A request's context descends from
the context the server started under, without its cancellation: it carries the
process root's values, and cancelling the root does not cut a request short -
graceful shutdown still lets it finish
(`TestRequestCarriesServerStartContextWithoutItsCancel`). A long-lived handler
of its own watches `stopping.Done(r.Context())` the same way, or is wrapped in
`stopping.Cancel`, which cancels its request context once the server stops.
The model context server wraps its streams that way: the GET a client holds
open on the streamable endpoint, and the SSE endpoint
(`TestModelContextServerStopEndsStreamableStream`); a POST still finishes. A
test that proves a stream ends injects a short `WithShutdownTimeout` on the
lifecycle server, so a stream that does not end fails in that time rather
than in `constant.ShutdownTimeout`.
Themes are the `Theme*` constants in `pkg/web/constant`, Pico custom property
overrides, and a downstream repository can add its own.
