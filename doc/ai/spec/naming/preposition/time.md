# Time

Time words - from, until, since, after, before, at - are the commonest
prepositions, and most of them name a parameter or a span.

## Moments

A moment is named for the event it is the time of, and the noun says what kind
of value it is: `<Event>Time`, as Google's API guide spells timestamps
(`create_time`, `update_time`, AIP-142) and Go's `ModTime()`. `CreatedAt` is
`CreateTime`, `ExpiresAt` `ExpireTime`, and a function answering a moment
`DueTime()`; a boolean keeps the bare state, `Deliverable` beside
`DeliverableTime`. The column moves with the field, `created_at` to
`create_time` (`database.md`); only a tag spelling another system's wire stays
(`wire.md`). gorm fills `CreatedAt` and `UpdatedAt` by their names, so a
renamed field carries `autoCreateTime` or `autoUpdateTime`.

## The moment in the parameter

A cursor or cutoff is an argument, not a word of the name: `Notes(after)`,
whose zero cursor means every note, `PruneSnapshots(cutoff)`, `Versions(since)`.
Overloads differing by a moment collapse into one function the caller passes
it to, `Price(at)` for a `PriceAt` and a `priceOf`. Two
orders are two methods, and only `Recent` marks newest first
(`../README.md#choosing-words`).

## Windows

A from-and-until pair is one noun, a window, its ends `Start` and `End`
(`go:pkg/tool/goclauded/types/usage_window.Window`). A query's bounds are
`go:pkg/time/window.Window`: an open end is said - `Start()` and `End()` answer
`(t, bool)` - never a zero. A span of time whose ends are always known is
`go:pkg/time/interval.Interval`. Both are half-open: they contain their start
and not their end, so two spans that meet never both claim the instant they
share, and a store bounds a query `>= start` and `< end`.

## Bounds and ages

An absolute bound is the end of the window it sets, `Start` or `End`. A bound
given back from now is an age: `MaximumAge` for "since 24h", `MinimumAge` for
"before 1h", and the `--since` flag constant is
`go:pkg/argument/constant.MaximumAge`. An age past which something reads stale
is its maximum age, HTTP's max-age, named for its subject:
`SnapshotMaximumAge`. A conditional request's time is its `ConditionalTime`,
and a time kept per key is named for what it marks. A moment held as a number
names its unit: epoch seconds are an epoch (`ResetEpoch` beside a string
`ResetTime`, `go:pkg/tool/goclaude.StatusLineRateWindow`).

## Feeds

Browsing and following are two read models, never one method with a mode. A
listing pages by limit and offset, newest first, and a page's start is its
`Offset` whatever the wire calls it (Jira's `startAt`,
`go:pkg/atlassian/jira/basic/response.Comments`). A consumer tailing an
append-only log reads past a cursor in identifier order, which neither misses
nor repeats a row as new ones land - keyset pagination, named for what it is:
`go:pkg/prometheus/alertmanager/history/store.Store.Feed`, its parameter `after`
the last identifier seen. A feed hands back a `go:pkg/feed.Page` - its records,
the `Next` cursor and whether `More` follow, read exactly by fetching one past
the limit (`go:pkg/feed.Cut`) - so no consumer works out its cursor or guesses
the end from a full page. Over REST, `More` is a `Link` header with
`rel="next"`. A walk past a time cursor is a feed too: `MattermostFeedPageSize`.
