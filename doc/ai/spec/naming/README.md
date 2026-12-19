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

## Package names

One word is for the basic package structure - `constant`, `unit`, `option`,
`face`, `service`, `store`, `daemon`, `client`, `web` - and for a concrete
object its parent leaves unambiguous (`habitica/task`, `errors/absent`). A
package for a role or a concept takes two words, the content and then the role
the field already names: `outage_tracker`, `peer_collector`, `stall_client`,
`connection_supervisor`. The package carries the second word so the type inside
stays short - `outage_tracker.Tracker`, never `tracker.OutageTracker`. Two words
are a recall requirement, not a style: a tree of single-word concepts overloads
whoever reads it, and the test is whether the name reads cold in an import list
without holding the tree in your head. More than two words when the thing is
more specific; the count is not a quota, and a name never grows by stacking
roles onto it.

A lone concept word is where near-synonyms creep in - `hold`, `link`, `stream`
and `connection` beside `guard` and `peer` - and a word that makes code speak
(`keeper`, `holder`, `reacher`) is a coined agent rather than a role. A word the
tree already uses is not stepped around with a near-synonym: the shared role
stays the suffix and a first word classifies, as `connection_supervisor` sits
beside goprocessd's `process_supervisor`. Before a name is proposed, every other
use of its words in the tree is read, and one name comes with its reasons; three
candidates mean the thing is not designed yet.

## Choosing words

Prefer the short word and the concrete noun for identifiers: `path` over
`outputPath`, `name` over `fileName`, "fail" over "error". This is about the
words inside a name, not a package's own word count. Locals and receivers take
single letters where the type says enough; function parameters take words,
because a caller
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
