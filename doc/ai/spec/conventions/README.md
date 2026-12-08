# Coding Conventions

How Go code reads here, beyond what the linters settle. Read the leaves before
writing Go. `task lint` enforces and fixes what can be checked mechanically -
one identity per file, call layout, line length - and its findings name the
rule they apply; a file holding several identities splits with gosourced's
`extract_to_file`.

- `style.md` - nesting, function size, chaining, pointers, defer, strings
- `constants.md` - where constants live, the vocabulary leaf, splitting
- `constructors.md` - `New`, `Stub`, `NewEnvironment`, option structs
- `imports.md` - forbidden imports, alias rules
- `interfaces.md` - generic and domain interfaces, mocks

Beside them: `../naming.md` for identifiers, `../comments.md` for comments,
`../package-design.md` for when a type earns its own package,
`../stdlib-wrappers.md` for the panicking wrappers, `../error-handling/` for
the PanicOnError strategy and `../testing/` for tests.
