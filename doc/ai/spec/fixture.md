# Fixture Pattern

Where the static files tests read live, and how a test reaches them. Read it
before adding a fixture file. They live under `fixture/<subdirectory>/` at the
repository root, found through the git root, so a path never depends on where
the test runs.

## Helpers

`pkg/assert/fixture` takes the subdirectory and the file name:

| Helper | Gives |
|--------|-------|
| `fixture.Path(...)` | the absolute path, for code that takes a path |
| `fixture.Read(...)` | the content as a string |
| `fixture.Open(t, ...)` | an open `*os.File`, closed on cleanup |

From `pkg/vulnerability/unit/debian_test.go`, a fixture as a fake upstream's
answer:

```go
s := upstream_server.New(
	t,
	upstream_server.WithAnswer(
		fixture.Read(systemConstant.VulnerabilityPath, "debian.json"),
	),
)
```

## Subdirectories

Each subdirectory holds one domain's fixtures, and its name is a constant in
`pkg/system/constant`, such as `VulnerabilityPath` or `MarkdownPath`, added with
the subdirectory. A repository using soil keeps its own subdirectory constants
in a constant package of its own.

## Fixture content

Fixtures use boring synthetic vocabulary: reserved names (`host.example`,
`server.test`), NATO-alphabet placeholders, generic technical nouns. Never
invent sensitive-looking names or values, such as `CardNumber`, recovery codes
or card digits: this repository is public, and an invented structure outlines
a private one as well as a copied one does. That holds while writing; a scan
at push time is the second net, not the first.

## No testdata directories

Fixtures go under `fixture/` rather than into a package's `<path>/testdata/`, so
they stay discoverable and shared across packages. The exception is Go source
packages a test loads as its input: the lint integration tests'
`<path>/testdata/src/` and gosourced's `pkg/tool/gosourced/service/testdata/`.
