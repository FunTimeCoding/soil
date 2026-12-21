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
- `vocabulary.md` - the words a preposition was standing in for: await,
  outcome, successor, import, drop, compare, hook
- `wire.md` - a name over a tag, a value or a keyword someone else spells

## Where a preposition is fine

- interface implementations and test names
- yes/no states: a bool field, a bool answer taking nothing (`AtCapacity()`),
  a question opening with `In` (`InStock(name)`); a question with an argument
  and a preposition inside it goes to the noun that owns it, as
  `StockedInAisle(label)` does to `aisle.Stocks(label)`
- a parameter or local that is the bare word, such as `from` or `since`
- rates, a unit rather than a relation: `HoursPerDay`
- an act carrying `to` or `on` mid-name, outside the word table's places:
  `AddToRepository`

Nothing else is an exception, however well argued: an exemption left in is a
precedent the next name cites. Code that cannot change - generated code,
another module's declarations - is outside the check because the check never
sees it.

## The checks

`preposition_name` checks every defined name through the word table in
`pkg/lint/constant/preposition.go`, and `unread_receiver` flags a method that
never reads its receiver, exempting interface implementations. Neither is
registered yet. `gocheck preposition [path...]` counts what they would flag,
by word, kind, scope and area.
