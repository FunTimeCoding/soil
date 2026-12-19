---
base: pkg/gitlab
---

# Entity Wrapper Spec

How a client library for an external system wraps the system's entities and
renders them for the command line. Read it before adding a client package or a
new entity to one. `pkg/gitlab/job/` is the example for an entity over an
imported library; `pkg/linkace/` for a hand-rolled JSON client with `basic/`,
paging and `FromDaemon`.

## Entities

Each entity has its own package, `pkg/<domain>/<entity>/`, holding a struct of
plain data with no client and no HTTP in it. `New` maps the library's type onto
it and keeps the original on `Raw`, so a caller can still reach a field the
entity doesn't expose:

```go
func New(v *gitlab.Job) *Job {
	return &Job{
		MonitorIdentifier: monitorConstant.GoGitLab.Integer64Identifier(v.ID),
		Identifier:        v.ID,
		Name:              v.Name,
		Status:            v.Status,
		Stage:             v.Stage,
		Create:            v.CreatedAt,
		Link:              v.WebURL,
		Raw:               v,
	}
}
```

`NewSlice` wraps a list the same way, and a scraper parses HTML into the entity
through `from_<source>.go` factories. The client method calls the library and
hands the result to the entity package - `job.NewSlice(result)` - so parsing
lives in one place.

The entity renders itself with `Format(f *option.Format)`, composing one
private formatter per field in `format_<field>.go` (`console-status.md`).
Fallback values for missing data, such as `JobNoUser`, belong to the domain's
`<path>/constant/` package in an entity-prefixed file like `constant/job.go`,
where goaudit expects them, not inside the entity package.

## Paging

An upstream that pages is fetched whole behind each list read, through one
loop of its own generic over the row type, which stops on the upstream's own
signal of more - a next link or a cursor, never a short page
(`go:pkg/netbox.Client.DeviceRoles`). Where an edge answers a page at a time,
that collection also gets its page read, in pairs: a generic `page.Page[T]`,
`LinksPage(page)` returning one page, and `Links()` calling it in a loop to
fetch everything. MCP tools convert their offset to a page number; REST passes
the page number through.

A cursor-paged API's page carries the items and a `Next` cursor that is empty
on the last page (`pkg/errors/sentry/page/page.go`). Its fetch-all loop stops
with an error if a cursor fails to advance, and an MCP tool answers with the
cursor so the caller can pass it back for the next page.

## The basic client

Prefer an importable, maintained Go library for the API. Where none exists, a
JSON API gets a hand-rolled `basic/` subpackage that the top-level client
embeds and wraps into entities; `basic/` also serves as scaffolding while
exploring an API before choosing a library. A scraper or a single endpoint can
do HTTP directly.

`basic.New` takes the base locator rather than a host, so a test can point it
at a local server. It configures one `pkg/web/requester` with the authorizer
and headers. The requester classifies every status through its table, so
`basic.New` sets only what differs for this API: a row with `WithStatus`, a
reason reader with `WithReason` for an API that refuses in HTML or plain text,
and the subject with `WithSubject`. `WithRefusal` is for a body that changes
what a status means. A 200 that carries an error envelope is checked after
decoding.

An upstream that returns warnings with its data gets a result type carrying
both, in its own leaf package with `New(value, warnings)`
(`pkg/prometheus/query_result`). The warnings travel with the data, not as a
second return value or a panic.

## Output and argument types

JSON shapes that serve one layer live in a subpackage named for that layer,
one file per type, so the package name carries what a suffix would:
`response.Link` sits beside the domain's `link.Link` instead of a `LinkData`.

| Shape | Package |
|-------|---------|
| shared by REST and MCP | `<path>/convert/` |
| MCP responses only | `<path>/model_context/response/` |
| REST responses only | `<path>/server/response/` |
| MCP input | `<path>/model_context/argument/` (`model-context.md`) |
| store results named like its methods | `<path>/result/` |

The last row keeps `result.Status` apart from the store's own `Status()`.
