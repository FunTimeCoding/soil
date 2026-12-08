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
| `<path>/service/` | the use cases the surfaces call |
| `<path>/face/` | one full interface per client |
| `<path>/daemon/` | the owner that builds everything and mounts the surfaces |
| `<path>/server/` | the REST surface (`generated-api.md`) |
| `<path>/model_context/` | the MCP surface (`model-context.md`) |
| `<path>/web/` | the HTML surface (`service-tool/web.md`) |
| `<path>/convert/` | response shapes shared by REST and MCP |
| `<path>/client/` | the daemon's own client, for its tool and other daemons |
| `<path>/generated/` | oapi-codegen output, never edited by hand |

`<path>/constant/` holds data and no logic (`conventions/constants.md`), and
services and faces are described in `service-tool/daemon.md`, and the shared
web parts in `service-tool/web.md`.

## Dependency direction

Imports point down: types at the bottom, then constants and the model, then
stores, then services, then the surfaces. Nothing imports upward, or sideways
between peers on the same level. Surfaces call services rather than stores,
and the surfaces and the daemon's client are imported only by the daemon's
wiring and by tests. When two packages need each other's types, the shared
types move down to `<path>/types/`, or an interface to `<path>/face/`.

## Types and model

`<path>/types/` is a subtree from its first type, with one sub-package per
type - `<path>/types/template/`, `<path>/types/image/` - following the
one-type-with-methods rule (`package-design.md`). `<path>/model/` stays flat
while it holds one entity, and splits into sub-packages such as
`<path>/model/machine/` when a second entity with methods appears. The types
say what the domain looks like; the model says how it is stored.

## No helper packages

`<path>/helper/` and `<path>/util/` become junk drawers, so they aren't used.
Each kind of function has a real home:

- Query or classification logic over domain data goes in a registry (below).
- A utility with one consumer is a private function in that consumer.
- A thin wrapper around a stdlib call is inlined where it is called.
- A function several siblings share usually works on domain data, and belongs
  in a registry or a domain package.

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
