---
base: doc/ai/spec
---

# Multi-Instance Daemons

How one daemon deployment serves several instances of one kind - several
Proxmox hypervisors, Prometheus servers or PostgreSQL databases - and routes
each request to the instance it names. Read it before building or extending a
daemon that bridges an upstream with more than one deployment to reach. The
plumbing is `pkg/inventory/`; gobserved is one to copy, and
`grep -rl 'inventory.Load\[' cmd` finds the rest.

## The instance type

The daemon's `<path>/types/<upstream>_instance/` package holds the instance
struct, named for what it is an instance of - the upstream's own library name
where soil has one: `go:pkg/tool/gopostgresd/types/postgres_instance.Instance`,
`go:pkg/tool/gobserved/types/observability_instance.Instance` for a stack of
four parts, `go:pkg/provision/types/downstream_instance.Instance`. A bare
`instance.Instance` says nothing at the use site, and two daemons' instances
could not meet in one file without aliases. Credentials live in the instance
rather than in environment variables, so each instance authenticates on its
own. `InstanceName()` and `InstanceHost()` on the pointer receiver make it an
inventory entry, `InstanceHost()` returning what `list_instances` shows. An
optional `Validate() error` runs per instance at load. The package also
declares the alias the rest of the daemon writes as
`*postgres_instance.Inventory`:

```go
type Inventory = inventory.Inventory[Instance, *Instance]
```

A rule spanning instances, such as goproxmoxd's unique index per instance, is a
function over the inventory that `main` calls after loading it.

## The inventory file

The file is YAML with an `instances` list. `main` loads it with
`inventory.Load` from the `--inventory` flag, which defaults to
`INVENTORY_PATH` or the identity's `InventoryPath(home)`. A missing file,
malformed YAML or a failed `Validate` panics at startup. A test builds an
inventory in memory with `inventory.New`.

A deployment mounts the file read-only, usually from a secret. It is the only
source of instance configuration; the environment still carries the daemon's
own settings, such as error reporting and telemetry.

## Resolution

Every surface resolves an instance through `inventory.Resolve`:

| Asked for | Answer |
|-----------|--------|
| a name the inventory lacks | `not_found` |
| nothing, with no instance configured | `not_configured` |
| nothing, with one instance | that instance |
| nothing, with several instances | `not_selected` |

## The daemon

The daemon holds the inventory, a `Selection` from
`go:pkg/generative/model_context/selection` and one `pool.Pool` per kind of
client. Services get the pool, and surfaces get the inventory and the
selection (`service-tool/daemon.md`).

A pool builds an instance's client on first use from the daemon's build
function and keeps it. What it keeps is a
`go:pkg/inventory/instance_client.Client` - the client of the outside system
and that instance's guard together. The raw client stays private: a service
calls it only through `instance_client.Guarded` or `instance_client.Attempt`,
so no call can pass the guard, and the daemon hands each instance's `Guard()`
to `Workers()`. A failed build isn't kept, so the next call retries,
and a name outside the inventory is `not_found`. `Forget(instance, c)` closes
and drops that client, so the next call builds a new one. The daemon's
`Close()` closes each pool, which closes every client it built that has a
`Close()`. The build function comes from the option's factory, so a test hands
one mock per instance name (`testing/double.md`).

## MCP surface

The MCP server holds `instance_tool.New(inventory, selection, r)`, whose
`Register` adds `list_instances` and `use_instance` only when two or more
instances are configured; with one there is nothing to choose. A handler
resolves before touching a client and answers a resolution error by its class
(`error-handling/mcp.md`):

```go
instance, e := s.instances.Resolve(x)

if e != nil {
	return s.answer(x, e)
}
```

`use_instance` stores the choice against the MCP session, which exists in the
legacy protocol versions soil's MCP setup pins. The server is built
`WithSessionEnd(selection.Clear)`, so a session's choice is forgotten when the
session ends.

The identity carries the instance sentence as a conditional paragraph, so a
single-instance deployment doesn't tell the model to call tools it lacks. From
`pkg/tool/gobserved/constant/constant.go`:

```go
WithInstructions(
	"Prometheus queries and rules, Alertmanager alerts and silences, and Grafana dashboards kept as files in git.",
	paragraph.New(
		inventoryConstant.MultiInstance,
		inventoryConstant.MultiInstanceInstruction,
	),
)
```

The server renders it with
`instance_tool.Instructions(constant.Identity, len(i.Instances))`.

## REST surface

`instance` is an optional query or body parameter, which the handler resolves
by passing the generated `*string` straight to the inventory's
`ResolveParameter`, so leaving it out follows the same rule. A resolution error
answers by its class (`error-handling/README.md`): `not_found` is a 404,
`not_selected` a 400 and `not_configured` a reported 500. Every resolving
operation declares its 404.

## Command-line surface

The choice belongs to the invocation, so it lives on the command context every
command receives, as `pkg/tool/goproxmox/command_context` holds it. `New`
registers one persistent `--instance` flag from
`go:pkg/inventory/constant.InstanceFlag` and `InstanceUsage`, bound to the
context, and no command declares its own. Each command puts the context's
value into its request params, and the REST server resolves it, an empty
value the same as an absent one.

## Testing

A two-instance MCP test drives the daemon through its test base with two
instance names, as `pkg/tool/gobserved/unit/metric_instance_tool_test.go`
does: a tool refuses before `use_instance`, and `list_instances` decodes into
`instance_response.Response` with the chosen instance active. Where the daemon
has mock clients, a tool also follows the selected instance's mock.
