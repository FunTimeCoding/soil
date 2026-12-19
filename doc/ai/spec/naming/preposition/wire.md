# Names Over Another's Text

A tag, a constant's value or a keyword's spelling belongs to the wire, the
grammar or the command it spells, and stays as it is. The Go identifier over
it is ours and is named for what the thing is.

## Fields

A field over a wire is named for what it holds, its tag unchanged: Jira's
changelog item is `{Old, OldText, New, NewText}` over `from` and `to`
(`go:pkg/atlassian/jira/basic/response.ChangeItem`), a message's `from` is its
`Sender`, OAuth's `expires_in` a token's `LifetimeSeconds`, the slim TSDB's
`MetricSeriesCounts` over `series_count_by_metric_name`
(`go:pkg/tool/gobserved/convert/metric_convert.SlimTSDB`).

## Constants

A constant over a value takes its siblings' `<what>` plus role shape: the
literal-edit markers `AppendMarker` and `InclusiveEndMarker`, sed's `-i` as
`EditFlag` beside gofmt's `WriteFlag`. A header is `<what>Header`:
`RetryDelayHeader = "Retry-After"`, `ContentTypeHeader`.

## A family named for its tokens

A family named for the tokens it spells is renamed whole, so it keeps one rule:
salt's Jinja vocabulary is named for grammar concepts - `TagLoop = "for"`,
`KeywordMembership = "in"`, `loopStatement` - and a GraphQL enum's members for
what they select. Prior art naming a node for its keyword, as Python's `ast`
does with `For` and `ImportFrom`, is no exception.
