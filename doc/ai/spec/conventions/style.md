# Statement Style

How a function body reads, beyond what the linters fix. Read it before writing
Go here.

Avoid deep nesting: guard clauses and early returns rather than nested blocks.
Aim for about 15 calls or fewer per function. Pass a return value straight into
the next call when nothing else reads it: `p.WritePKGINFO(p.CreateArchive())`.

A pointer to a value is `new(expr)`, Go 1.26's form, for any expression, such
as `new(true)` in gitlab's list options, rather than a temporary and `&t`.

A `defer` sits right after the resource is created, and after its error check
where there is one. From `pkg/system/unit/packager_tester/control_tar.go`:

```go
controlFile := system.Open(controlTarPath)
defer errors.PanicClose(controlFile)
```

A named struct type this module owns travels as a pointer, and the scope is
the whole chain rather than the one site a finding names: parameters, and the
slices and maps that carry it, not only returns. `value_return` checks returns;
the rest is judgment. Converting forces the constructor the codebase already
wants, since `&pkg.X{}` trips `struct_literal` for owned packages. Generated
types stay by value, since oapi-codegen types can't be made to travel by
pointer. A type that must travel by value, such as a map key or a value
compared on a hot path where a pointer would allocate each time, is declared
with `//goanalyze:value-type` and its reason directly above it; a bare directive
doesn't count.

Strings join with `join.Empty(a, b)` from `pkg/strings/join` when nothing is
formatted, and `fmt.Sprintf` only when something is: numbers, padding, mixed
types. A long prose string, such as help text, stays one long line.
