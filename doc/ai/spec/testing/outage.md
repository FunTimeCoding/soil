# Outage Tests

How a guarded daemon proves every operation behaves when a peer is down, and
what a test can and can't prove about a guard. Read it before writing or
extending a daemon's outage table.

## The outage table

A guarded daemon with a REST or MCP surface has an outage table built with
`go:pkg/web/outage_tester`. It runs every REST operation and MCP tool against a
peer that is down, each on a fresh daemon built by the daemon's
`<path>/unit/outage_server` over one shared reporter, so no operation inherits
a guard another one opened. The double fails with
`go:pkg/web/outage_tester.RefusedDial`.

The table declares the daemon's usual reach and names the operations that
differ from it, using `go:pkg/web/constant.OutageReach`:

| Reach | The operation |
|-------|---------------|
| `OutageReaches` | opens the outage and answers `unavailable` |
| `OutageDegrades` | opens the outage and answers anyway |
| `OutageElsewhere` | leaves the guard closed |

From `pkg/tool/gobandd/unit/outage_table_test.go`, a netbox outage that every
operation leaves alone but `RequestPower`, which degrades:

```go
outage_tester.New(t).Operations(
	func(r *memory.Memory) (*model_context_server.Server, func() error) {
		return outage_server.New(t, r, gonetboxdConstant.Identity.Name())
	},
	spec,
	webConstant.OutageElsewhere,
	map[string]webConstant.OutageReach{
		"RequestPower": webConstant.OutageDegrades,
	},
	nil,
	nil,
)
```

`unavailable` is a 503, or a tool error carrying the guard's own outage text,
and no reach reports. An exception or override naming something the daemon
doesn't serve fails by name.

## Traps

The guard is found by name. `serve` hands back the daemon's own guard's
`Unavailable` through `Tester.Guard`, which fails when no guard carries the
peer's name. An index into `Workers()` could hand a table expecting
`OutageElsewhere` some healthy guard that passes whatever the names do.

An empty fixture never reaches the peer. An operation that stops at
`not_found` never opens the guard, and fails as never having reached it.
Override its argument with a placeholder the operation refuses, or seed the
state it needs in `serve` when one write without the peer provides it. State
the peer itself must create, or a fixture that grows per tool, isn't the
table's to build: the service test reaches that path with the peer stopped, and
the table declares the reach the placeholder meets.

A provisioning runner that was never started waits on `sync` forever, so
`serve` closes it before the table calls anything.

## What proves the guard

A quiet class reads the same whether a guard is in front or not, so an outage
test alone can't prove the guard. What only the guard does can: the next call
failing at once, without asking the peer.

The double has to fail the way the client does. A dial failure is a
`connection.Failure`, and a hand-built `net.OpError` classifies as one only
around a real errno, `os.NewSyscallError("connect", syscall.ECONNREFUSED)`; a
bare `unreachable` error passes through as a refusal, and the guard never
opens. A test that points a real client at a down peer, with no double between,
gives it `go:pkg/web/outage_tester.Tester.RefusedAddress`, a closed server's
address.

The guard answers `unavailable` on the call that opens the outage but reports
it only after `Lasting`, five minutes, so a fast test counts the peer's calls,
not the reporter's events. A guard comes back only through its probe loop, on a
real timer starting at `ProbeMinimum`, so a test that needs the peer back
instead fails a call with a fault the guard passes through untouched.
