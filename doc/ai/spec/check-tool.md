# Check Tool Spec

Pattern for CLI tools that fetch, filter, and display entities from external
systems.

## Package Structure

```
cmd/go<tool>/
└── main.go                         # main(): register arguments, parse, build option, call Check

pkg/tool/go<tool>/
└── ...                             # New(): the verbs, when the tool has several

pkg/<domain>/check/<entity>/
├── check.go                        # Check(o): orchestrates collect → filter → format → print
├── collect.go                      # collect(): private, fetches entities from client
├── print_notation.go               # printNotation(): JSON output for monitoring
└── option/
    ├── <entity>.go                 # Option struct (named after entity, not "Option")
    └── new.go                      # Factory: New() *<Entity>

pkg/<domain>/constant/
└── constant.go                     # Format preset (option.Color.Copy() + domain tags)

pkg/monitor/
└── item/constant/constant.go       # Item identifiers for monitor.NoRelevant()

pkg/argument/
└── constant/constant.go            # Argument name constants (Copyable, Notation, All, etc.)
```

## Entry Point

See `entrypoint.md` for `main` and sentry setup.

After the standard entrypoint setup, `main()` registers check-specific flags
(copyable, notation, all) on the argument instance, builds the option struct,
and calls `Check()`.

## Option Struct

Plain struct with bool/string fields. No methods beyond `New()`.

```go
package option

type Issue struct {
    Notation bool
    All      bool
    Copyable bool
}
```

Factory in `new.go`:

```go
func New() *Issue {
    return &Issue{}
}
```

## Check Function

`Check(o *option.Option)` is the canonical name. It orchestrates:

1. Collect entities
2. Handle notation mode (early return)
3. Build format from domain preset
4. Apply option flags to format
5. Iterate and print

```go
func Check(o *option.Issue) {
    elements := collect()

    if o.Notation {
        printNotation(elements, o)

        return
    }

    f := constant.Format

    if o.Copyable {
        f.Tag(tag.Copyable)
    }

    for _, e := range elements {
        fmt.Println(e.Format(f))
    }

    if len(elements) == 0 {
        monitor.NoRelevant(item.GoJira.Plural)
    }
}
```

## Collect Function

`collect()` is private, extracts data fetching from the check function. Returns
a slice of entity pointers.

```go
func collect() []*issue.Issue {
    return query.Open(
        common.Jira(),
        environment.Required(constant.DefaultProjectNameEnvironment),
    )
}
```

## Notation Mode

Every check tool must support `--notation` for monitoring integrations. Notation
produces JSON output via `printNotation()` and returns early before the format
loop.

`printNotation()` takes a slice of entities and the option struct. It follows a
fixed structure:

```go
func printNotation(
    v []*issue.Issue,
    o *option.Issue,
) {
    r := report.New()

    for _, e := range report.Trim(
        v,
        r,
        o.All,
        item.GoJira,
    ) {
        r.AddItem(
            item.GoJira,
            e.MonitorIdentifier,
            constant.Warning,
            e.Title,
            e.Link,
            e.Create,
        )
    }

    r.Print()
}
```

The steps:

1. `report.New()` - create a report
2. `report.Trim(v, r, o.All, item)` - cap the slice unless `--all` is set
3. `r.AddItem(item, identifier, severity, detail, link, create)` - add each
   entity as a report item
4. `r.Print()` - output JSON

Each entity must expose `MonitorIdentifier`, `Link`, and a timestamp field for
`AddItem`. The severity (`constant.Critical`, `constant.Warning`) is
domain-specific.

Items are registered in `pkg/monitor/constant/collector.go` via
`collector.New(command, name, plural)`.

## Format Preset

Each domain defines a base format in its `<path>/constant/constant.go`:

```go
var Format = option.Color.Copy()
```

The check function copies this preset and applies option flags. Common flag
mappings:

| Option        | Format effect            |
|---------------|--------------------------|
| `Copyable`    | `f.Tag(tag.Copyable)`    |
| `Extended`    | `f.Extended()`           |
| `Fingerprint` | `f.Tag(tag.Fingerprint)` |

## Common Check Flags

Most check tools register the same boolean flags on the argument
instance. Flag name constants live in `pkg/argument/constant/`.

| Constant             | Flag         | Description                                        |
|----------------------|--------------|----------------------------------------------------|
| `constant.Copyable`  | `--copyable` | Disable OSC8 links and add a copyable link instead |
| `constant.Notation`  | `--notation` | JSON output                                        |
| `constant.All`       | `--all`      | Include filtered items                             |
| `constant.Verbose`   | `--verbose`  | Verbose output                                     |

Domain-specific flags (e.g., `--critical`, `--set`) are registered
on the same instance in `main()`.

## Multi-Entity Domains

Some domains have multiple entity types that each warrant their own check.
The domain gets one entrypoint with a subcommand per entity (`entrypoint.md`,
Subcommand Main), and each entity its own check package, sharing the domain
client and constants.

```
cmd/go<tool>/
└── main.go                             # Entrypoint for the domain

pkg/tool/go<tool>/
├── main.go                             # Cobra root, one AddCommand per entity
├── <entity1>_command.go                # Flags bound onto option.<Entity1>
└── <entity2>_command.go

pkg/<domain>/
├── client.go                           # Shared client
├── new.go                              # Client factory
└── constant/
    └── constant.go                     # Shared Format preset

pkg/<domain>/check/<entity1>/
├── check.go
├── collect.go
├── print_notation.go
└── option/
    ├── <entity1>.go
    └── new.go

pkg/<domain>/check/<entity2>/
├── check.go
├── collect.go
├── print_notation.go
└── option/
    ├── <entity2>.go
    └── new.go
```

Each check package follows the same structure as a single-entity tool. The key
differences:

- **One entrypoint, a verb per entity**: the subcommand binds its flags
  straight onto the entity's option struct (`result.Flags().BoolVar(&o.All,
  ...)`) and calls `Check(o)` in `Run`; it registers its own `--notation`
- **Separate check packages**: `check/<entity1>/` and `check/<entity2>/` are
  siblings
- **Separate monitor items**: each entity has its own `collector.New()` entry,
  its command the tool and the verb (`"gobserve alert"`) - gomonitor splits it
  on spaces and appends `--notation`
- **Shared domain**: client, constants, and format preset live in the parent
  domain package
- **Separate option structs**: named after the entity (`Job`, `Request`,
  `Outdated`), not the domain

Examples: `gobserve` (Alertmanager alerts and silences, Loki logs),
`gomodule` (stale dependencies and licenses). The system's name joins the path
when the bare entity noun does not say which system it means: `goforge github
job` beside `goforge gitlab job`, `gobserve sentry issue` beside the flat
`gobserve alert`. A tool may mix both depths.

## No Relevant Output

When no entities match, print a standard message:

```go
if len(elements) == 0 {
    monitor.NoRelevant(item.GoJira.Plural)
}
```

Items are registered in `pkg/monitor/constant/collector.go`.
