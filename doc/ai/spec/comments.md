# Comments

What becomes of a comment in code. Read it before writing one, or when
`stray_comment` flags one. Code carries its meaning in names, types,
constants, tests and call sites; prose beside it reads as authoritative but is
never compiled or tested, so it goes false silently while looking maintained.

## What the analyzer allows

`stray_comment` flags every comment, test files included, in a repository
whose `strata/tool/goanalyze.yaml` sets `comment: true`, as soil's does.
Machine directives and generated files pass, and so do three texts:

- `// pass` inside a deliberately empty block or case
- `// marker` inside an empty body whose emptiness is the pattern
- one `// Reference: <url>` directly above a declaration, the URL alone

A reference names the upstream API a client speaks or the spec a type mirrors.
Every other comment moves to where it can be checked, and then goes. One that
seems to need keeping anyway is raised, not suppressed.

## Where it goes

| The comment | Becomes |
|-------------|---------|
| restates the name or a constant, narrates the line | nothing |
| heads a section inside a function | an extracted function |
| says what a variable holds | a rename |
| says what a block does | an extracted, named function |
| says which case this is | a named case or enum value |
| explains a magic number | a named constant |
| justifies an edit | the commit message |
| records a design decision or teaches the domain | the design doc |
| describes what the code should do later | a seed |

Where a comment exists because the code is unclear, the refactor beats
deleting it: deleting leaves the code unclear, and the refactor puts the
meaning where the compiler checks it and the reader can't skip it.

A design decision goes to the design doc whole, and the code keeps nothing,
neither a pointer nor a summary. The reader who needs the why finds the
design doc; the reader of the function doesn't need it. A comment a paragraph
long is design documentation written in the wrong file.

## In tests

A comment on a test is a claim the test isn't making, and it reads as
documentation rather than as an unchecked assertion. A comment saying a
rejected write "leaves the cache warm", beside a test that only checks a
boolean, describes a second test that was never written. In order of
preference:

- an untested claim gets its assertion
- a tested claim gets a test name that states it (`testing/README.md`, Test
  names)
- a test making several claims splits into one test per claim

`TestRejectionHoldsAtEveryBatchSize` needs nothing above it. A claim that won't
fit in a name is more than one claim.
