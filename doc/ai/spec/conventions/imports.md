# Imports

How imports are named. Read it before adding an import that collides or one of
another domain's `constant` packages. `go:pkg/source/imports.Decide` decides
every name, and gofix and gosourced both call it: gofix applies the `constant`
rule and, among collisions, the version pairs, numbered fallbacks (`chain1`)
and layout-root packages on every run, and suggests the rest.

The `forbidden_import` analyzer refuses `flag` and testify and names the
replacement. A new ban goes into the analyzer, not only a document.

## Aliases

Package names and import aliases carry no acronyms.

A `constant` package has one name across the tree. Your own domain's
`constant`, the one whose domain directory holds the file (the deepest when two
do), is imported plain. Every other `constant` carries its domain, collision or
not: `webConstant`, `consoleConstant`, `stringsConstant`. A snake_case domain
joins lower camel, `goModConstant`, and the global `pkg/constant` takes the
module's name: `soil` in soil, a downstream repository's own name in that
repository.

Any other package takes an alias only when names collide in the same file. The
plain name goes, in order, to the standard library, the import sharing the
longest path with the file, the deeper package, the one already imported plain,
and the first by path. A version-named package (`v1`) never keeps it: two
colliding `v1`s become `meta` and `core`. Every import that loses the plain
name takes its subsystem, the directory above it, `generated` for an
oapi-codegen `<path>/server/`, or the subsystem plus its name when that is
taken. A directory whose name is banned or no identifier is skipped for the one
above it: `apimachinery`, not `api`.

A package at the layout root that loses the plain name takes the module name
plus its own: `soilErrors` beside the standard `errors`, `soilTime`,
`soilFace`. The bare module name stays with the global `constant`.

Colliding mocks all carry their owner: each `mock_client` in a collision takes
`<owner>Mock`, the owner being the directory above it with `client` and `unit`
climbed past, as in `sshMock` and `goquerydMock`. A lone mock stays plain.

A third-party package that loses the plain name keeps the alias it has, and so
does one whose path yields no usable name. Third-party is any module outside
the gosourced inventory, or outside the file's own module without one.
