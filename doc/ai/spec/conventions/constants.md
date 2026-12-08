# Constants

Where constants live, how they are named, and where a type that a constant
table uses goes. Read it before adding a constant or a vocabulary type. The
linters keep constants out of other packages (`stray_constant`), functions and
record types out of constant packages (`constant_declaration`), and literals
where a constant already holds the value (`string_constant`).

## Placement

A constant goes into the nearest `<path>/constant/` package, exported even
when one package uses it today. Constant packages exist only at `pkg/<domain>/`
and `pkg/tool/<name>/`, with `pkg/constant` as the global home; a deeper
sub-package shares its subsystem root's rather than growing its own.

The vocabulary lives in `constant.go`. A payload rather than a vocabulary goes
to a domain file beside it, such as `style.go` for CSS, `script.go` for
JavaScript, `query.go` for SQL and `sample.go` for data blobs and fixture text,
which keeps `constant.go` readable. A new kind of payload earns its own file
too. Subsystem vocabularies sharing one constant package take a file per
subsystem only once the package outgrows a single readable file.

A name stands alone, readable without the file around it, which is what lets a
whole subsystem vocabulary sit in one `constant.go`. It takes its subsystem as
a qualifier first, the `http.MethodGet` shape, only when collision or ambiguity
forces it: `SystemdCommand`, `LiteDialectName`, `MattermostHostEnvironment`.
A distinctive name keeps its shortness.

Constants group in `const (...)` blocks per semantic domain, separated by blank
lines. An iota enum's named type and its values move together into a file
named after the type, as `variable_kind.go` holds `VariableKind`; separating
them across packages makes an import cycle. A constant package carries no build
tags, valid while it imports nothing tag-gated.

## The vocabulary leaf

A type with behaviour, such as methods, named transforms or a constructor,
lives in a leaf package: `types/<name>` at the subsystem root, or a concept
package like `pkg/time/day`. A leaf imports nothing above the standard library
but other leaves, local or library, and constant homes; a downstream repository
imports soil's leaves freely. The constant package then states the vocabulary
as tables typed by the leaf, importing it one way, and machinery acts on both:
`types/<name>` <- `<path>/constant/` <- machinery.

A record type gets its leaf even without methods, and its table stays in the
constant home. Enum values never live in the leaf, even when their type does;
when the leaf's own machinery consumes them, they move up to the next constant
home instead. A constructor cycle resolves the other way: the constructor moves
down to the leaf (`day.New`), so the constant package builds values without
importing machinery. A table field may hold a function when it references a
named leaf function.

## Reuse and naming

Reuse an existing constant such as `go:pkg/web/constant.ListenPort` or
`go:pkg/argument/constant.Name`. MCP parameter names shared across tools live in
`generative/constant`.

A value is an honest, full word too, not only the name: `Link = "link"`, not
`Link = "url"`.

When the same string serves different layers, each layer gets its own constant
even while the values match: `go:pkg/git/constant.MessageArgument` and
`go:pkg/constant.ModuleArgument` are both `-m`, git's commit message flag and
`go list -m`, and `ParameterQuery` is `query` both in `pkg/web/constant` for a
URL and in `generative/constant` for an MCP tool. They can diverge
independently, and one shared constant would couple them.

A constant used across several tools or packages, such as `FormMethod` for
HTML forms in `pkg/web/constant`, belongs in soil's shared vocabulary rather
than duplicated in each consumer.
