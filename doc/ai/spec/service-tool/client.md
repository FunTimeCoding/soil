---
base: pkg/tool/goatlassiand
---

# External API Client

How the client for a third-party upstream is shaped: Habitica, Mattermost,
Jellyfin, GitLab and the like. Read it before writing or extending one;
`pkg/gitlab/` is the one to copy. The client for our own daemon is
`<toold>/client/` instead (`generated-api.md`, The daemon client).

The client lives at `pkg/<domain>/` and talks to the upstream directly. That
package is client-only: the store, domain types and `model_context/` of the
daemon over it belong in `pkg/tool/go<tool>d/`. `New` takes the host and
credentials, `NewEnvironment` reads them from the variables named in
`<domain>/constant`, and the daemon builds the client through its factory
(`daemon.md`), so no surface imports it.

## Must and Non-Must Pattern

A client method returns `(value, error)`, and MCP and REST handlers answer the
error by its class. A `Must` twin panics instead, for command-line tools and for
workers under lifecycle recovery. From `pkg/gitlab/must_runners.go`:

```go
func (c *Client) MustRunners(
	x context.Context,
	all bool,
) []*runner.Runner {
	result, e := c.Runners(x, all)
	errors.PanicOnError(e)

	return result
}
```

A Must twin exists only where a caller panics. Its callers are counted by
receiver, not by name, since a `MustRunners` on another type is not a caller,
and a twin with none is deleted before the client's full face is written, so
the face carries no operation nobody calls. Every consumer of an upstream
client moves onto its full face and mock in the change that writes them.

A method that composes other calls, such as `ProjectsWithFile` or
`TagRunners`, calls the plain variants and returns the first error. A method
body never calls a Must variant: the panic is the caller's choice, and a plain
signature that panics underneath breaks the MCP and REST callers the pair
exists for.

A client that owns nothing, opening a connection per call, has no `Close`,
and neither does its face.

## Find Pattern

A lookup where absence is a valid outcome returns
`Find<Noun>(...) (*T, bool, error)`: the flag carries absence and the error
carries failure, rather than a `nil, nil` soft miss callers must remember to
check. Where absence is exceptional for every caller, the lookup returns a
typed `not_found` instead. A `<Noun>Exists` variant wraps a lookup and swallows
only `not_found`, as gitlab's `FileExists` wraps `File`; `FindBranchRequest`
is the Find shape. A list is neither: an empty slice is a complete answer, not a
miss.
