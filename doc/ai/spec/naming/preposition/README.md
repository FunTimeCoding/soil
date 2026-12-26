# Prepositions

A preposition in a name marks the place where a noun became an argument: the
name describes its argument list rather than the thing, and the reader has to
remember what each preposition stands for. Move the name onto that noun, or
say what the thing is:

| Name | Becomes | Leaf |
|------|---------|------|
| `PriceOf(item)` | `item.Price()` | `owner.md` |
| `RemoveFromList` | `list.Remove` | `owner.md` |
| `UserByName(name)` | `User(name)`, the parameter naming the key | `lookup.md` |
| `UserByMail`, `UserByIdentifier` | `User(user_query.New().Mail(m))` | `query.md` |
| `PostsByAuthor(author)` | `AuthoredPosts(author)` | `lookup.md` |
| `ListItemsInAisle` | `ListAisleItems` | `lookup.md` |
| `EventsFrom`, `EventsUntil` | `Events(window)`, its `Start` and `End` | `time.md` |
| `NotesAfter(cursor)` | `Notes(after)`, or a `Feed(after, limit)` | `time.md` |
| `CreatedAt`, `ExpiresAt` | `CreateTime`, `ExpireTime` | `time.md` |
| `ValueBefore`, `ValueAfter` | `Old`, `New` | `pair.md` |
| `EnabledInFirmware` | `FirmwareEnabled` | `state.md` |
| `WaitForJob` | `AwaitJob` | `vocabulary.md` |
| `SortByAge` | `CompareAge` for `slices.SortFunc` | `vocabulary.md` |
| `RetryAfter = "Retry-After"` | `RetryDelayHeader` | `wire.md` |

The leaves:

- `owner.md` - a missing owner, the owner as receiver, acts on their noun, a
  method never reading its receiver
- `lookup.md` - one key, a role, a set, a composition, a search
- `query.md` - a collection read by more than one criterion
- `time.md` - moments, windows, bounds and ages, cursors and feeds
- `pair.md` - the two ends of a change, a move, a comparison or a message
- `state.md` - a yes-or-no state: its subject, the sibling's word, what
  happened, the domain's word, the positive side
- `vocabulary.md` - the words a preposition was standing in for: await,
  outcome, successor, import, drop, compare, hook
- `wire.md` - a name over a tag, a value or a keyword someone else spells

## Where a preposition is fine

- test names, and implementations of an interface declared outside our own
  modules - a gorm hook's `BeforeCreate`, an `io.WriterTo`'s `WriteTo`; an
  interface we declare is ours to name, so its implementations are checked
- a question opening with `In` (`InStock(name)`); a question with an argument
  and a preposition inside it goes to the noun that owns it, as
  `StockedInAisle(label)` does to `aisle.Stocks(label)`
- a parameter or local that is the bare word, such as `from` or `since`
- rates, a unit rather than a relation: `HoursPerDay`
- `With` opening a setting, in exactly three shapes: a functional option
  returning its package's `Option` (`go:pkg/ssh.WithPassword`), a builder
  method returning its receiver (`go:pkg/web/requester.Requester.WithHeader`),
  as itself or as an interface it implements
  (`go:pkg/browser/chromium/protocol.Protocol.WithTimeout`), or its receiver
  and an error when it validates its input
  (`go:pkg/tool/gosecurityd/types/system_selection.Selection.WithLabelText`),
  or a derived copy of a context or request, as `context.WithValue` is
  (`go:pkg/web/guard.WithPrincipal`). A constructor taking a setting is one
  `New` with options, never a `NewWith…`; a bare `Timeout(d)` reads as a query,
  so an option keeps its `With`. A copy of a slice or map with one change is
  `Override` or `Drop` (`vocabulary.md`), and anything else led by `With` -
  a field, a type, a helper that acts - is named for what it is

Nothing else is an exception, however well argued: an exemption left in is a
precedent the next name cites. Code that cannot change - generated code,
another module's declarations - is outside the check because the check never
sees it.

## The checks

`preposition_name` checks every defined name through the word table in
`pkg/lint/constant/preposition.go` and runs in goanalyze, so lint fails on a
name carrying one anywhere in it, outside the list above. `unread_receiver`
flags a method that never reads its receiver, exempting interface
implementations; it is not registered yet. `gocheck preposition [path...]`
counts what `preposition_name` flags, by word, kind, scope and area.
