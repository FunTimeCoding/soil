# Constructors

Which constructors a package has and what each takes. Read it before adding a
type or a constructor; when a type earns its own package is
`../package-design.md`.

An own package has one `New()`. It takes positional parameters while the call
still reads, and is zero-argument when call sites set different field
combinations after construction; beyond that, a blank `New()` plus field
assignments or a chain, chosen per type. In a bag, each struct something builds
gets `NewFoo`, the role struct too (`NewInput` in an `input` bag), and a decode
shape only the decoder fills gets none. Constructors are functions, so they
never taint a bag.

A second word behind `New` can mean a package is missing. When the qualifier
names a thing, as in `NewStoreTester`, that word is the package it asks for:
extract `store_tester/` with a plain `New()`. When it names a flavour of the
same construction it stays: `NewEnvironment` reads the same type from the
environment, `NewMemory` opens the same database in memory. Tester packages
aren't exempt, and sit beside the tests they serve
(`pkg/strings/unit/strings_tester`).

`NewEnvironment()` reads the variables named in the package's constants and
calls `New()`, which always takes them explicitly. From
`pkg/tool/gomonitord/client/new_environment.go`:

```go
func NewEnvironment() *Client {
	return New(
		locator.Environment(
			constant.HostEnvironment,
			constant.PortEnvironment,
			constant.InsecureEnvironment,
		),
		environment.Required(constant.TokenEnvironment),
	)
}
```

`Stub()` returns a zero-value pointer, for gorm model references
(`AutoMigrate`, `Model`, `Delete`) and for a return path that needs something
beside its error; real construction is `New()`.

A tool's `<path>/option/` package names its structs after the domain, such as
`option.Build` or `option.Log`, rather than `Option`, and `New()` returns a
pointer. A configuration type outside it is `<name>_option.Option`
(`../package-design.md`, Where a Type Goes).
