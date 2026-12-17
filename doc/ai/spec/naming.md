# Naming Conventions

How identifiers are named, for the choices the tools leave to you. Read it
before naming a type, a package or an environment variable, and when the
naming analyzer flags a segment it cannot fix itself.

The `goanalyze` naming analyzer (`pkg/lint/analyzer/naming/`) bans identifier
segments, and `gofix` replaces the ones with a mechanical answer. The lists are
code: `pkg/lint/constant/suggestions.go` holds the segments with a
replacement, `pkg/lint/constant/no_suggestion.go` the ones without.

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

## Local variables

`gofix` names locals by the letters of their type - `e`, `f`, `g` for errors,
`x` for a context, `z` for a gzip writer - and steps through the word's
letters when one is taken. Take its answer.

A local that would shadow an imported package takes a letter, and the package
keeps its name.

When letters run out, use a short `<verb>Fail` such as `saveFail`. Needing a
descriptive error name usually means the function wants splitting, and better
still is no variable at all: `errors.PanicOnError(call())`.

On `*Server` methods the receiver is `s` and the `*http.Request` is `q`.

A function literal's parameter of a struct type takes its letter the same way,
since no caller reads a closure's signature: a cobra `Run` names its
`*cobra.Command` `c`, or `o` when an outer `c` is captured, then `m`.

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

## Prepositions

A preposition in a name marks the place where a noun became an argument. Move
the name onto that noun:

| Name | Becomes |
|------|---------|
| `PriceOf(item)` | `item.Price()` |
| `UserByName(name)` | `User(name)`, the parameter naming the key |
| `RemoveFromList` | `list.Remove` |
| `ListItemsInAisle` | `ListAisleItems` |

A role becomes a qualifier, as in `AuthoredPosts(author)`, and a from-and-until
pair becomes one noun, a window. A method that never reads its receiver is a
function, or a method of what it does read.

The `preposition_name` and `unread_receiver` analyzers check this but are not
registered yet; the words they count are in `pkg/lint/constant/preposition.go`.
Prepositions are fine in:

- interface implementations and test names
- yes/no states: a bool field, a bool answer taking nothing (`AtCapacity()`),
  a question opening with `In` (`InStock(name)`); a question with an argument
  and a preposition inside it goes to the noun that owns it, as
  `StockedInAisle(label)` does to `aisle.Stocks(label)`
- moments: names ending in `At`, `ShippedAtColumn`, a function answering a time
- a parameter or local that is the bare word, such as `from` or `since`

## Environment variables

Variable names are singular, even when the value is a comma-separated list:
`CREDENTIAL_REVEALED_FIELD`.

A path's suffix says what it points at: `_PATH` names a file and `_DIRECTORY`
a directory. `_FILE` means a value read from that file, as in
`POSTGRES_PASSWORD_FILE`.

Transport and trust are separate variables. `*_INSECURE` selects http over
https and goes to `locator.Environment`; `*_UNTRUSTED` skips certificate
verification and goes to a pool built with `Untrusted()`. An endpoint can need
either or both, which one flag cannot say. Client options split the same way,
`WithInsecure` and `WithUntrusted`.
