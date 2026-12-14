---
base: pkg/tool/gonetboxd
---

# Model Context Protocol Integration

How a daemon exposes MCP tools beside its REST API. Read it before adding a
tool or a parameter. `pkg/tool/gonetboxd/` is the example to copy:
`model_context/`, `model_context/argument/`, `convert/` and `service/`.

## Package and mounting

The tools live in `<path>/model_context/`, a sibling of `<path>/server/`,
imported without an alias - not `mcp`, since package names spell out
acronyms, and not `tool` or `toolset`. The package mounts through the daemon's
`Mount` on the same `guard.Mux` as REST, so one port serves both
(`generated-api.md`).

`New` takes the services its tools call, the reporter and the recorder - never
the daemon - and closes none of them (`service-tool/daemon.md`, Services). It
builds the server through `pkg/generative/mark/server`, which brings panic
recovery, telemetry through `WithRecorder`, and input schema validation.

The MCP server it builds has a `Close`, so the package's `Server` has one that
releases it. The daemon builds the package in its own `New`, taking the
recorder beside the reporter, holds it in one field, mounts it in `Mount` and
closes it in `Close`, as it does every other surface it owns
(`service-tool/daemon.md`, Surfaces).

`register.go` makes one `AddTool` call per tool, each handler in its own file;
a large daemon splits it into `register_<group>.go` files. Tool names and
tool-specific parameter names are constants in the daemon's `constant/`, and a
parameter name several daemons share is a `Parameter*` constant (below).

## Handlers

New tools use typed handlers. From gonetboxd's `register_clusters.go` and
`list_clusters.go`:

```go
s.server.AddTool(
	mcp.NewTool(
		constant.ListClusters,
		mcp.WithDescription("List all NetBox clusters"),
	),
	mcp.NewTypedToolHandler(s.ListClusters),
)

func (s *Server) ListClusters(
	x context.Context,
	_ mcp.CallToolRequest,
	_ struct{},
) (*mcp.CallToolResult, error) {
	result, e := s.service.Clusters()

	if e != nil {
		return s.answerMessage(x, e, "clusters not listed")
	}

	return response.SuccessAny(convert.Clusters(result))
}
```

A tool with parameters takes a struct from `<path>/model_context/argument/`
whose json tags match the parameter names; one without takes `struct{}`. The
untyped form, `r.RequireString` and `validator.New(&r)`, is legacy.

The schema validation already refuses a missing required argument or a wrong
type, so a handler writes no required checks - only a guard against an
explicitly empty string, which the schema lets through. The framework is the
validator; there is no second validation layer.

MCP numbers arrive as `float64` and are cast at the call site. A number whose
zero means something, such as "0 for all", is a `*float64` that is nil when
absent; an identifier stays a plain `float64`, since zero is never valid for
it.

A request that can't be parsed answers `response.Fail`. Every other error goes
through `s.answer` or `s.answerMessage`, which answer by class
(`error-handling/mcp.md`). Results go out through `response.SuccessAny` for
JSON and `response.Success` for text.

## Responses

A tool answers with a shape made for the model rather than the raw domain
object. A
nested, shared or sensitive shape goes through an exported function in
`convert/`, which `server/` uses too; a flat result of a few fields can be an
inline `map[string]any`. Where the slim types live is `entity-wrapper.md`,
Output and argument types; each has its own file with `New<Type>` and
`New<Type>Slice`, and snake_case json tags so renaming a Go field doesn't
change a key (`gogitlabd`, `goproxmoxd`).

`SuccessAny` strips the entity-wrapper `Raw` field at any depth, but that is a
floor rather than the design: everything else on the object still ships unless
`convert/` shapes it.

A paginated list slices with `paginate.Slice` and returns the total before
slicing, so the model knows how much it hasn't seen.

## Service layer

A tool parses its input, calls the service and formats the result; it holds
services and never a client (`service-tool/daemon.md`, Services). The
service, in `<path>/service/`, takes domain language - names rather than
identifiers - and absorbs what both surfaces would otherwise repeat: an
operation that needs several upstream calls, a name-to-identifier lookup, or a
workaround for an upstream quirk such as a PATCH that wants unchanged fields.

## Shared parameters and helpers

Parameter names reused across daemons, such as `query`, `limit` and
`identifier`, are the `Parameter*` constants in
`pkg/generative/constant/model_context.go`.

Two parameters widen a response, and each is registered through its helper in
`pkg/generative/model_context/option` rather than an inline `mcp.WithBoolean`.
`option.Raw()` adds the entity-wrapper `Raw` field: the argument struct names
it `Raw bool` with `json:"raw"`, and the handler answers through
`response.SuccessAnyRaw`. `option.Unfiltered()` keeps fields a service would
remove as noise, such as kubernetes `managedFields`. They are not synonyms -
one adds a field, the other stops fields being removed. A parameter
that shows a class hidden by default is an `include_*` parameter and stays in
the tool's own `constant/`, as `gokubernetesd`'s `include_muted` does.
