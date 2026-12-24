# The Word It Stood For

Often a preposition stands in for a word the domain or the standard library
already has. Take that word.

## Acts

- **Awaiting.** Waiting for something is awaiting it: `AwaitJob`,
  `go:pkg/peer.Await`. A tool takes the act and what its description leads
  with, and an MCP tool name or a bridge command is ours, renamed with the
  permission rules and docs that name it.
- **A conversion is named for what it gives back**, never `To…`, as the
  `<path>/convert/` packages already are
  (`go:pkg/tool/gohabiticad/convert.Stats`).
  Text into a value is a parse and a value into text a format, both in the
  value's own package as `strconv` has them - `integers.Parse`,
  `integers.MustParse`, `integers.Format`; another shape is named for itself,
  beside its source (`camel.Snake`, a page's `Markdown`). The standard
  library's `strings.ToLower` is the one idiom this departs from.
- **Into ours.** A conversion from another's representation into our type is
  `Import`: `go:pkg/vulnerability/national_database/score.Import`. A
  constructor beside a type that owns the bare name is `New<Type>`.
- **A copy with one change** of a table or map is `Override` or `Drop`:
  `go:pkg/web/refusal.Table.Override`, `go:pkg/web/refusal.Table.Drop`.
- **A filter names what it drops**: `drop<What>`, as `go:pkg/notation.Drop`;
  a text cleaner strips instead (`stripComment`).

## Answers

- **An outcome** is what a call ends in, success or failure as its caller sees
  it (`outcomeText`) - not a response or a reply, which a transport failure
  never got.
- **A successor** is the element after a match (`go:pkg/strings.Successor`),
  and where the standard library has the function, ours goes (`slices.Index`).
- **A party or an amount** a `by` named is that noun: alertmanager's
  `go:pkg/prometheus/alertmanager/alert.Alert.Inhibitors`, a step crossed
  (`math.CrossedExcessStep`).
- **A value of a curve.** A type answering one number for a point is evaluated
  by `Value(x)`, since the field holding it already names the quantity.

## Orders and hooks

- **The standard library sorts, ours compares.** A sort by a key is a
  comparator for `slices.SortFunc`, named `Compare<Key>` as `cmp.Compare` is:
  `go:pkg/atlassian/jira/issue.CompareAge`,
  `go:pkg/prometheus/alertmanager/alert.CompareStart`. A comparator is
  ascending; a descending order is named for itself -
  `go:pkg/atlassian/jira/issue.CompareRank`, highest score first,
  `go:pkg/prometheus/alertmanager/alert.CompareRecency`, newest first. An order
  that is not a key sort is a noun for what it returns (`alert.SeverityOrder`).
- **A hook is named for its point.** A callback a test injects, a struct
  holds or a function takes is a hook, the point it runs at its noun:
  `go:pkg/vfs/layer.Layer.CommitHook`, the mocks' `StatusHook`, a waker's
  `wakeHook`.
- **An observer's method is named for its event**, the one name every
  implementer shares: a login observer has `Login`, as an attachment observer
  has `AttachmentChange`. A method that sets an event off is a verb for what it
  does, as the input binding's `Reaction` is.
- **An event attribute someone else spells** keeps its value under a name for
  what it holds: htmx's `hx-on:` is an `ExtendedEventPrefix`, a chip's
  `onclick` is set by `ClickScript` (`wire.md`).

## Filler

"With" and "for" often add nothing: `SignPackage`, `Refresh`. A name comes from
what the thing returns or fills and the word its code already says - an
adjective standing in for that word is a dodge, as a `knownModel` that is the
lookup `model(name)`.

## Glyphs

A character constant takes the glyph's name, as its siblings `Ampersand` and
`Colon` do, even where the common name carries a preposition: `"@"` is
`go:pkg/strings/constant.Arobase`.

## Maps and lists

A map is named for what it holds, as almost every map local in the tree
already is - `searches` beside `scores` and `bodies`, a status line's
`tagLines`. A map clashing with a name in scope restructures first and takes a
role word second (`index`). A parameter shaped as a standard library interface
takes that interface (`image.Image`), so its method's name leaves our code. A
tester mirroring a builder's `With…` methods hands out the builder instead.
