---
base: pkg/gitlab
---

# Entity Wrapper Spec

Pattern for wrapping entities from external systems with CLI rendering support.

## Package Structure

```
pkg/<service>/
├── client.go                 # Client struct with http.Client and base URL
├── new.go                    # Client factory
├── <entity>.go               # Client method to fetch single entity
├── <entities>.go             # Client method to fetch entity list
├── constant/
│   ├── constant.go           # Service-level constants (e.g., Host)
│   └── <entity>.go           # Entity constants, entity-prefixed
├── <entity>/
│   ├── <entity>.go           # Pure struct definition
│   ├── format.go             # Main Format(f *option.Format) method
│   ├── format_<field>.go     # Per-field formatters (private)
│   ├── new.go                # Factory from external type
│   ├── new_slice.go          # Slice factory
│   └── from_<source>.go      # Parsing factories for HTML sources (scraper only)
└── example/
    └── read.go               # CLI usage example
```

## Example: GitLab Jobs

### Entity Struct

`job/job.go`:

Pure data, no client references:

```go
package job

import (
    "github.com/funtimecoding/soil/pkg/gitlab/project"
    "gitlab.com/gitlab-org/api/client-go/v3"
    "time"
)

type Job struct {
    MonitorIdentifier string
    Identifier        int64
    Name              string
    Status            string
    Stage             string
    Create            *time.Time
    Link              string

    Project *project.Project // nil unless enriched

    Trace string // empty unless enriched and job failed

    concern []string

    Raw *gitlab.Job
}
```

### Constants

`constant/job.go`:

Fallback values for missing data live in the service's `constant/`
package as an entity-prefixed concept file - never as a
`constant.go` inside the entity package (the constant placement
rule; goaudit flags strays):

```go
package constant

const (
    JobNoUser    = "no user"
    JobNoProject = "no project"

    JobFailConcern = "fail"
    JobTimeout     = "timeout"
)
```

### Main Formatter

`job/format.go`:

Composes field formatters into a status line:

```go
package job

import (
    "github.com/funtimecoding/soil/pkg/console/status"
    "github.com/funtimecoding/soil/pkg/console/status/option"
    "github.com/funtimecoding/soil/pkg/console/status/tag"
)

func (j *Job) Format(f *option.Format) string {
    s := status.New(f)

    if f.HasTag(tag.Identifier) {
        s.Integer64(j.Identifier)
    }

    s.String(j.formatName(f))

    if f.HasTag(tag.Project) {
        s.String(j.formatProject())
    }

    s.String(
        j.formatUser(),
        j.formatDate(f),
        j.formatConcern(f),
    )
    s.DetailLink(j.Link, "GitLab", "")

    return s.RawList(j.Raw).Format()
}
```

### Field Formatter

`job/format_name.go`:

Each field has its own formatter with color support:

```go
package job

import (
    "github.com/funtimecoding/soil/pkg/console"
    "github.com/funtimecoding/soil/pkg/console/status/option"
)

func (j *Job) formatName(f *option.Format) string {
    if f.UseColor {
        return console.Cyan("%s", j.Name)
    }

    return j.Name
}
```

### Field Formatter with Fallback

`job/format_concern.go`:

Handle missing values gracefully:

```go
package job

import (
    "github.com/funtimecoding/soil/pkg/console"
    "github.com/funtimecoding/soil/pkg/console/status/option"
    "github.com/funtimecoding/soil/pkg/strings/join"
)

func (j *Job) formatConcern(f *option.Format) string {
    if len(j.concern) == 0 {
        return ""
    }

    result := join.Comma(j.concern)

    if f.UseColor {
        result = console.Yellow("%s", result)
    }

    return result
}
```

### Factory

`job/new.go`:

Wraps the external library type into a pure entity:

```go
package job

import (
    "github.com/funtimecoding/soil/pkg/monitor/item/constant"
    "gitlab.com/gitlab-org/api/client-go/v3"
)

func New(v *gitlab.Job) *Job {
    return &Job{
        MonitorIdentifier: constant.GoGitLab.Integer64Identifier(v.ID),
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

### Slice Factory

`job/new_slice.go`:

```go
package job

import "gitlab.com/gitlab-org/api/client-go/v3"

func NewSlice(v []*gitlab.Job) []*Job {
    var result []*Job

    for _, e := range v {
        result = append(result, New(e))
    }

    return result
}
```

### Daemon Bridge Factory

`<entity>/from_daemon.go`:

When a CLI calls a daemon's REST API instead of the upstream
directly, the generated client returns its own types (e.g.
`client.Link`). A `FromDaemon()` constructor maps these back
to domain types so `Format()` stays available -
`pkg/linkace/link/from_daemon.go` is one.

```go
package link

import "path/to/generated/client"

func FromDaemon(v client.Link, host string) *Link {
    return &Link{
        Identifier: int(v.Identifier),
        Title:      v.Name,
        Link:       v.Link,
        Host:       host,
    }
}
```

`FromDaemonSlice()` follows the same pattern as `NewSlice()`.
The `host` parameter enables `Format()` to build clickable URLs.

### Page Type

`page/page.go`:

When an upstream API paginates, expose page-level access via a
generic page type alongside the fetch-all methods
(`pkg/linkace/page/page.go`):

```go
package page

type Page[T any] struct {
    Items       []T
    Total       int
    CurrentPage int
    LastPage    int
    PerPage     int
}
```

Client methods come in pairs: `Links()` fetches all (loops
internally), `LinksPage(page)` returns one page. The fetch-all
method calls the page method in a loop. MCP tools use page
methods with offset-to-page conversion. REST endpoints pass
the page number through directly.

An API that pages by cursor has no page numbers to fill, so
its page carries the items and the next cursor -
`Page[T]{Items, Next}` (`pkg/errors/sentry/page/page.go`),
`Next` empty on the last page. The fetch-all loop follows
`Next` and refuses a cursor that does not advance; an MCP
tool answers its rows with the cursor, which the caller
passes back for the page after.

### Client Method

`pkg/gitlab/project_jobs.go`:

Client handles the library call, delegates parsing to the entity package:

```go
package gitlab

import (
    "github.com/funtimecoding/soil/pkg/gitlab/job"
    "github.com/funtimecoding/soil/pkg/gitlab/project"
)

func (c *Client) ProjectJobs(p *project.Project) ([]*job.Job, error) {
    result, _, e := c.client.Jobs.ListProjectJobs(p.Identifier, nil)

    if e != nil {
        return nil, e
    }

    return c.enrichProjectJobs(job.NewSlice(result), p), nil
}
```

## The `basic/` Subpackage

**First, look for an importable client library.** Many APIs have well-maintained
Go clients (GitHub, GitLab, Prometheus, etc.) - prefer those over building from
scratch. `basic/` exists for two situations: (1) no good library exists and a
hand-rolled HTTP client is the permanent solution, or (2) as temporary
scaffolding while exploring an unfamiliar API before deciding whether to keep it
or replace it with a library later. `basic/` is omitted when the client is
simple enough to do HTTP directly (e.g., scraper clients using goquery,
single-endpoint tools).

When a client talks to a JSON API (vs. scraping HTML) and no suitable library
exists, the raw HTTP layer lives in a `basic/` subpackage. The top-level client
embeds it and returns typed entities. `basic/` holds a
`pkg/web/requester`, configured once with base locator, authorizer,
headers and, where needed, client and refusal reading.

```
pkg/<name>/
├── client.go          # Client struct: basic *basic.Client
├── new.go             # New(host, token string) *Client
├── new_environment.go # NewEnvironment() reads env vars, calls New()
├── <entities>.go      # Methods returning []*entity.Entity
├── must_<entities>.go # Must twins for CLIs and examples
└── basic/
    ├── client.go      # Client struct: api *requester.Requester
    ├── new.go         # New(base *locator.Locator, ...) *Client
    └── get.go         # Get(path, params, out) error
```

### Construction

`basic.New` takes the base locator rather than a host, so a test can
point it at a local server:

```go
func New(base *locator.Locator, token string) *Client {
    return &Client{
        api: requester.New(base).
            WithAuthorizer(bearer.New(token)).
            WithHeader(constant.Accept, constant.Object),
    }
}

func (c *Client) Get(path string, params map[string]string, out any) error {
    q := request.Get(path)
    for k, v := range params {
        q.WithParameter(k, v)
    }
    return c.api.Notation(q, out)
}
```

### Errors

Every method returns its error, classified by the requester's table:
404 is `not_found`, 409 `conflict`, 429 and the gateway statuses
`unavailable`, everything else `unexpected`, each with the message
`"<subject> status: <code>: <reason>"`; transport failures are
classified and free of query strings. `basic.New` sets only what
differs from the table - a row (`WithStatus`), the reason reader for an
API that refuses in HTML or plain text (`WithReason`), the subject
(`WithSubject`, default the request's host and path) - and keeps
`WithRefusal` for a body that changes what a status means. A
`validation` row answers with the upstream's reason alone, since it is
the caller's to read. A 200 with an error envelope is checked after
decoding. A CLI or example calls the `Must` twin.

### Wrapping into entities

The top-level client calls `basic.Get` and wraps results into entities:

```go
func (c *Client) Posts(tag string, limit int) ([]*post.Post, error) {
    var out []post.PostPayload
    if e := c.basic.Get("/posts", map[string]string{"tags": tag}, &out); e != nil {
        return nil, e
    }
    return post.NewSlice(out), nil
}
```

## Semantic Layer Subpackages

JSON shapes that serve a specific layer live in a subpackage named after that
layer. One file per type, named after the type. The package name removes
redundancy from type names (`response.Search` not `response.SearchResponse`).

### Output Type Filtering

`<path>/convert/` and `<path>/response/` hold the types that shape what
callers see. Scoped to where they're consumed:

- Types shared by both REST and MCP → `<path>/convert/` (top-level sibling
  of `<path>/server/` and `<path>/model_context/`)
- Types used only by MCP tools → `<path>/model_context/response/`
- Types used only by REST handlers → `<path>/server/response/`

`<path>/convert/` is the primary location - see `model-context.md`.
Layer-specific `<path>/response/` subpackages exist when a layer has output
shapes not shared with the other.

```
pkg/<name>/
├── response/
│   ├── link.go             # type Link struct (raw JSON from external API)
│   ├── link_response.go    # type LinkResponse struct (paginated wrapper)
│   ├── tag.go              # type Tag struct
│   └── tag_response.go     # type TagResponse struct
├── link/
│   ├── link.go             # type Link (domain, with methods)
│   └── new.go              # New(v response.Link) *Link
└── tag/
    ├── tag.go
    └── new.go
```

This eliminates the `Data` suffix problem - `response.Link` vs `link.Link`
provides disambiguation without a naming hack.

### MCP Tool Parameter Structs

`<path>/argument/` holds the JSON shapes for MCP tool input parameters. One file
per argument type. Lives inside `<path>/model_context/argument/` - scoped to the
layer that consumes it.

### Store Return Types

`<path>/result/` holds the exported types that a store returns to callers,
separate from the store's internal types and methods. Used when the store has
many return types that would otherwise collide with method names (e.g.
`result.Status` vs `store.Status()` method).

## Key Principles

1. **Structs are pure data** - no client references, no HTTP logic
2. **Entities own their presentation** - `Format(f)` method on the entity
3. **Client does HTTP only** - fetches response, delegates parsing
4. **Wrap external types** - `New(v *library.Type)` maps fields, stores `Raw`
   for passthrough
5. **Color is optional** - controlled by `option.Format.UseColor`
6. **Missing data has fallbacks** - constants like `NoUser`, `NoProject`
7. **Prefer importable libraries** - `basic/` is a fallback, not a default
