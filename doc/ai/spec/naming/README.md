# Naming Conventions

How identifiers are named, for the choices the tools leave to you. Read it
before naming a type, a package or an environment variable, and when the
naming analyzer flags a segment it cannot fix itself.

The `goanalyze` naming analyzer (`pkg/lint/analyzer/naming/`) bans identifier
segments, and `gofix` replaces the ones with a mechanical answer. The lists are
code: `pkg/lint/constant/suggestions.go` holds the segments with a
replacement, `pkg/lint/constant/no_suggestion.go` the ones without.

- `local-variables.md` - the letters `gofix` gives locals, and what to do when
  they run out
- `environment-variables.md` - singular names, path suffixes, transport and
  trust
- `preposition/` - a preposition in a name, and the noun it stands in for; the
  README is the entry `preposition_name` cites

## Banned segments without a mechanical fix

The answer depends on what the name holds:

| Banned | Where | Becomes |
|--------|-------|---------|
| `data` | local `[]byte` from `ReadFile` or `Marshal*` | `b` |
| `data`, `info` | local `FileInfo` | `i` |
| `data` | field with an opaque map or a Secret's `.data` | `Payload` |
| `data` | field with a request body | `Body` |
| `data` | field with text | `Content` |
| `data` | exported function's byte-slice parameter | the domain noun |
| `Data`, `Info` | type suffix | stripped |
| `handler` | struct serving routes | `Server` |
| `handler` | parameter taking a handler function | `serve` |
| `handler` | `handleAlerts` and the like | `alerts` |
| `config` | type or function name | `Configuration` |
| `config` | package-level settings struct | `Option` in `<name>_option/` |
| `llm` | any name | `model` |
| `tmp` | prefix | dropped |
| `doc` | local `*goquery.Document` | `d` |
| `data` | HTML `data-*` attribute | `Custom` (`CustomPrefix`) |

When stripping a suffix leaves a name the package already has, the type takes
`Payload` instead: `CommentPayload` beside `Comment`. Metadata about a tool or
runtime is `Meta`.

A segment naming a real artifact becomes that artifact's most specific name:
Alpine's `data.tar.gz` is `ArchiveFile` and `.PKGINFO` is `MetadataFile`, an
application's data directory is `StorageDirectory`, a CDN host is `AssetHost`.

## Choosing words

Prefer the short word and the concrete noun: `path` over `outputPath`, `name`
over `fileName`, "fail" over "error". Locals and receivers take single letters
where the type says enough; function parameters take words, because a caller
reads only the signature. Names use no `-ing` forms and no plurals,
environment variables included.

Compound names go from big to small, the domain noun first and the qualifier
after: `ImagePrefixGitHub`, `CertificateKindServer`. A small-to-big name such
as `GitHubPrefix` is drift to fix when you touch it.

Methods that differ only in order are separate methods, because Go has no
named arguments and `Seeds(since, 10, true)` tells the reader nothing.
`Versions(since)` walks oldest first and `RecentVersions()` newest first; the
moment goes in the parameter, not the name.

A gomponents builder is named for the component it returns, such as
`alertsTable` or `addForm`, and its file after it.
