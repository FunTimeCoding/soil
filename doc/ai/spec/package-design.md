# Package Design

How types are split into packages: one type with methods per package, bags
for plain data, and where each kind of type lives. Read it before adding a
type, or when `type_receiver` or `redundant_type_name` flags a package. Where
interfaces go is `conventions/interfaces.md`.

## The rule

A package has at most one type with methods, and that type is its identity,
named after the package, like `store.Store` and `alert_observer.Observer` in
goalertlogd (`go:pkg/tool/goalertlogd/worker/alert_observer.Observer`). Any
named type counts: a struct, a function type adapting an interface, a
`type Kind int` with `String()`. A face, a package of interfaces, holds no
adapter beside them; each adapter is a sub-package of the face named after it.

When a second type gains methods, it moves into a sub-package named after it,
taking its helper functions along. Functions without a receiver may sit beside
the package's type. A tool's root package often has no type with methods at
all, only `New()` or `Run()`, the subcommands and orchestration.

A receiver taints its package: the package holds that one type and no other
struct, exported or unexported. A data struct beside it moves out, to a bag,
the types directory, a sub-package, a sibling or a parent, whichever reads
right. A bag tainted by one stray receiver moves that struct out instead, or
the struct loses the receiver when the method has no callers.

Constructors and convert functions return pointers to our types, and a slice
of them is a slice of pointers, `[]*server.Tunnel`.

## Bag Packages vs Own Packages

A bag holds several structs and no methods, grouped by role:

| Bag | Holds |
|-----|-------|
| `argument` | MCP tool inputs |
| `request` | outbound wire bodies |
| `response` | wire bodies in either direction |
| `query` | read parameters |
| `record` | rows and scan targets |
| `result` | operation outcomes |
| `metric` | Prometheus holders |
| `call` | mock and tester recordings |
| `view` | shapes built for web pages |

A lone struct of a role is its own package, such as
`go:pkg/tool/gokubernetesd/types/apply_result.Result`, never a one-struct bag.

Our types get their own packages, and their shapes stay in bags. A type with
its own identity in our code, or one that gains behaviour such as a formatter,
a receiver or helpers, leaves the bag for a package named after it, like
`go:pkg/habitica/task.Task`. A type only ever moves out of a bag, never back in.

## Where a Type Goes

Moves never cycle: what something builds or reads stays below it. When a
receiver struct's fields use bag types that the bag itself builds on, the
leaves go down first, their closure to a leaf bag and the receiver struct above
it. A package can end as layers: data at the bottom, the receiver struct that
builds it above, functions using both on top.

A leaf follows its reach. Read only inside its head, it is a sub-package below
the head; read outside, it goes to the types directory. A head holds its parts
by reference, built with `New`, unless a reader depends on a copy by value.

`<tool>/types/` is a grouping directory, never a package: it holds the own
packages of a tool's types that aren't categorized further. A pair from one
exchange is one package named after the exchange, as
`go:pkg/tool/gogated/types/register` holds `Request` and `Response`, and a
configuration struct is `<name>_option` with `Option`. `<tool>/model/` does the
same for gorm models, apart from the store that migrates them. A library has
no tool level, so its types directory sits at the domain root
(`<domain>/types/`).

When names collide, the name takes its parent as a prefix, and field-identical
twins merge into one type. From the third type sharing a prefix, they move
into a sub-directory named by it.
