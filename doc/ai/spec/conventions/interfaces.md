# Interfaces

Where an interface lives and where its mock goes. Read it before declaring an
interface or writing a mock; how a double behaves is `../testing/double.md`.

A generic interface, importing no domain type, lives in `pkg/face/`, small and
shared like `io.Reader`: `Worker`, `Notifier`, `Clock`.

A domain interface, one that references a domain type such as
`*alert.Alert`, lives in `<domain>/face/` inside its domain, never in the
package that consumes it: domain types often import `pkg/face` already, so the
interface there would close an import cycle. `AlertSource` in
`go:pkg/prometheus/face` and `GitLabClient` in `go:pkg/gitlab/face` are two,
and a daemon's client faces sit in `<path>/face/`
(`../service-tool/daemon.md`).

An upstream provider's face is one `<domain>/face/` per domain, each interface
named for its provider: `JiraClient` and `ConfluenceClient` in
`go:pkg/atlassian/face`, `PostgresClient` in `go:pkg/postgres/face`. A provider
package keeps no face of its own. A face split into parts keeps the parts'
names in a one-provider face, like gitlab's `JobForge` and `IssueForge`, and
prefixes them with the provider in a shared one. A daemon's client keeps
`face.Client` in `<path>/face/` (`../generated-api.md`).

A face has no escape to the client's internals, such as `Basic()` or
`Nested()`: each thing a consumer reached through one becomes a method on the
client.

A mock is a hand-rolled struct in a `mock_*` package beside the real
implementation, such as `<path>/mock_client/` or `<path>/mock_notifier/`, with
methods that change its state during a test, like `Add()` and `Remove()`.
