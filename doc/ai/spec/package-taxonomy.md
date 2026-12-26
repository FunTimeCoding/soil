# Package Taxonomy

The packages a service tool grows beyond its base tree (`service-tool/`), what
each holds, which way imports point, and when to introduce one. Read it before
adding a package to a daemon or moving code between them. Not every tool needs
every package; one is introduced when its criterion is met, not before.

## Roles

| Package | Holds |
|---------|-------|
| `<path>/types/` | domain types with methods that aren't stored |
| `<path>/constant/` | declarative data: constants, instances, registries |
| `<path>/model/` | stored entities: gorm-tagged structs and their methods |
| `<path>/store/` | data access over the model |
| `<path>/metric/` | the daemon's own series: the instruments its services and workers record into, and the collectors that read state at scrape |
| `<path>/service/` | the use cases the surfaces call |
| `<path>/face/` | one full interface per client, and nothing else |
| `<path>/daemon/` | the owner that builds everything and mounts the surfaces |
| `<path>/server/` | the REST surface (`generated-api.md`) |
| `<path>/model_context/` | the MCP surface (`model-context.md`) |
| `<path>/web/` | the HTML surface (`service-tool/web.md`) |
| `<path>/webhook/` | the inbound surface: outside systems calling in, in their own formats - the routing, the signature checks and a handler per source |
| `<path>/domain/` | rules and calculations over domain data, with no I/O |
| `<path>/external/` | clients of systems outside the daemon |
| `<path>/worker/` | the lifecycle workers holding state (`service-tool/daemon.md`) |
| `<path>/convert/` | response shapes shared by REST and MCP |
| `<path>/client/` | the daemon's own client, for its tool and other daemons |
| `<path>/generated/` | oapi-codegen output, never edited by hand |
| `<path>/example/` | runnable usage, entered from `cmd/example/` (`example.md`) |
| `<path>/option/` | the daemon's configuration, built from its flags (`service-tool/README.md`) |
| `<path>/migrate/` | what a start does to the database, before the store is built |
| `<path>/unit/` | the unit tests and their testers |
| `<path>/integration/` | the integration tests, against real tools or services |

A daemon's top level holds these and nothing else: goaudit reports any other
package as `stray_package`, from the list in
`go:pkg/tool/goaudit/constant.PackageRoles`. A daemon still moving into them
names what it keeps under `stray_package` in its repository's goaudit
configuration (`go:pkg/tool/goaudit/constant.ConfigurationPaths`), so the
remainder is written down where the check reads it.

`<path>/types/`, `<path>/domain/`, `<path>/external/` and `<path>/worker/` are
category directories: no code of their own, one sub-package per concept, even
the first - `<path>/worker/life_runner/`,
`<path>/domain/certificate_authority/`. A package that fits none of the roles is
a sign the role is missing, not a place for a new top-level name. Shaping only
one surface shows lives in that surface; `<path>/convert/` holds what REST and
MCP share.

The REST surface serves the daemon's own contract, generated from its spec and
called by its own clients; `<path>/webhook/` serves contracts other systems own,
whose payloads, signing and retries are theirs. A webhook handler verifies the
call, decodes the payload through the sender's `<path>/external/` package -
the sender's records stop there, as any outside system's do - and calls the
service.

`<path>/metric/` holds one `Metric` type at its top level - the counters and
histograms an event records into where it happens - and each scrape-time
collector as a sub-package, `<content>_collector`
(`go:pkg/tool/goatlasd/metric/power_state_collector`). Nothing outside it sets
a gauge: state is read at scrape, by a collector or a `GaugeFunc`, from where it
lives (`service-tool/daemon.md`, Workers). An observer is the collector for its
own series, so those stay in its worker. Where a file needs soil's own
`pkg/metric` beside the daemon's, soil's is imported as `soilMetric`.

`<path>/constant/` holds data and no logic (`conventions/constants.md`), and
services and faces are described in `service-tool/daemon.md`, and the shared
web parts in `service-tool/web.md`.

## Dependency direction

Imports point down: types at the bottom, then constants, then the model with the
domain rules beside it, then the external clients, then stores with the
daemon's series beside them, then services, then the surfaces. A domain rule
over types alone sits below the model, which may call it -
`go:pkg/tool/gocertificated/model/record` encodes its material through
`go:pkg/tool/gocertificated/domain/text_armor` - and a rule that reads models
sits above them. Nothing imports upward, and peer roles - services,
surfaces, workers, each an entry into its own use case - never import each
other; what two of them share moves down. Surfaces call services rather than
stores, and the surfaces and the daemon's client are imported only by the
daemon's wiring and by tests. When two packages need each other's types, the
shared types move down to `<path>/types/`, or an interface to `<path>/face/`.

Inside a category folder, a concept may build on a more fundamental one, never
in a cycle: both of goqueryd's model adapters count through
`go:pkg/tool/goqueryd/external/count_tokenizer`. Two concepts that want each
other are one concept, or two that need a different split. An import pointing
up marks a misclassified package - a type that needs a domain rule is a rule
itself, or the rule belongs to the type - so the package moves, not the import.

An outside system's records stop at its external package: what it hands inward
is the daemon's own types, so a domain rule never takes another system's wire
shapes. `go:pkg/tool/goatlasd/external/inventory_reader.Read` turns the
inventory's records into hosts and builds
`go:pkg/tool/goatlasd/domain/host_index.Index` from those.

## Types and model

`<path>/types/` is a subtree from its first type, with one sub-package per
type - `<path>/types/template/`, `<path>/types/image/` - following the
one-type-with-methods rule (`package-design.md`). `<path>/model/` stays flat
while it holds one entity, and splits into sub-packages such as
`<path>/model/machine/` when a second entity with methods appears. The types say
what the domain looks like; the model says how it is stored. A store that maps
rows by hand, with raw SQL, keeps that mapping in the store, and the values it
assembles and returns are types:
`go:pkg/tool/gomemoryd/types/memory_record.Memory` gathers a memory with its
tags and metadata from three tables.

## No helper packages

`<path>/helper/` and `<path>/util/` become junk drawers, so they aren't used.
Each kind of function has a real home:

- Query or classification logic over domain data goes in a registry (below).
- A utility with one consumer is a private function in that consumer.
- A thin wrapper around a stdlib call is inlined where it is called.
- A function several siblings share usually works on domain data, and belongs
  in a registry or a domain package.
- Functions that check or read one bare value - a score threshold, an
  identifier with a structure - mean the value lacks its type. It becomes a
  type in `<path>/types/` with those functions as methods, converted where a
  surface reads it; `go:pkg/tool/gosecurityd/types/remediation_subject.Subject`
  is one.

## Registries

When `<path>/constant/` gathers query functions over its data - lookups,
predicates, splitting - they move to a struct with methods in its own package,
`<concept>_registry/`. `<path>/constant/` builds the instance and exports it,
and consumers call `constant.Registry.Method()`; `pkg/web/palette/registry` is
one. That keeps `<path>/constant/` declarative and gives the query logic a
testable home.

In `<path>/constant/`, constructed instances get `<concept>_<name>.go` files,
and registries get `<concept>_list.go` and `<concept>_by_name.go`. Instances
of different concepts in one package take their type as a suffix, so an image
`Debian` sits beside a template `DebianTemplate`.

## Flat packages

A package of 20 to 60 files around one struct or one import context stays
flat, grouped by file-name prefix such as `get_machine.go` and
`post_machine.go`. Shared helper functions and files of under about 80 lines
each are signs it should stay flat. Split it past about 80 files, or when a
subset doesn't depend on the shared struct - pure UI parts with no server
state can become their own package.
