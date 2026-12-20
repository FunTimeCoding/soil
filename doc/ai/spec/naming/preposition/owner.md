# The Owner

Most prepositions stand where a receiver went missing: the noun that should
answer for itself became an argument.

## A missing owner

Every `Of` is a query that belongs on its noun: `PriceOf(item)` is
`item.Price()`. A package-level function reading only one argument moves onto
that argument's type once the type is the code's own. A rule package
importing the entity it reads blocks the move until the entity's other readers
move too.

## The owner as receiver

Operations reading only one object are its methods once it is the daemon's own
type. gokubernetesd's cluster runs its own operations -
`go:pkg/tool/gokubernetesd/external/cluster_client.Client.Logs` and its
siblings - and the service only guards the call and picks the cluster. A shared
client is not that type; its operations stay on the client.

## Acts on their noun

An act is a verb and a query a noun, and the noun the act lands on owns the
verb: `RemoveFromList` is `list.Remove`, `ReleaseFromGrowth` is
`growth.Release`. A yes/no question with an argument goes to the noun that
owns it: `ContainsInSeason(at)` is `season.Contains(at)`.

## A method never reading its receiver

A method that reads only its arguments is a function, or a method of what it
does read - `unread_receiver` finds these. Where the arguments cannot host a
method, as `go/ast` and `go/types` values cannot, the question turns round so
the thing asked about is the subject and the preposition goes: a body
`defines` an object, a receiver `keeps` a field, a fact computed elsewhere is
asked as `isLending(f)` beside the `lends(…)` that computes it, and a list is a
noun (`variableReleases`).

## One operation, one name

A store method beside a free function running the same query on a passed
handle is one query: the handle goes into the store, `New(x).Items(work)`
inside a transaction. A public operation and the body it runs inside a
transaction it opened are one operation and its body -
`go:pkg/tool/gosourced/service/symbol.Service.RenameSymbols` and
`go:pkg/tool/gosourced/service/symbol.Service.renameBody` - since a case-only
twin collides with `file_identity`'s one name per file. Passes sharing one
workspace are methods of a run that owns it, and a variant taking one more
argument folds into the one function: two writers differing by an argument are
one writer taking it, where every value of the argument is a real variant. An
empty value meaning all is in-band signalling: a lookup refuses it, and a list
read takes a filter where nothing set means all (`query.md#list-filters`).

## In tests

A test indexing a result's entries only to assert one is the missing owner:
the result wants the read (`Entry(name)`, `Item(subject)`). A test reading one
filter after another splits into one test per filter, its result named for
what it holds (`entries`, `silences`), at the lowest layer that filters - never
a table of cases looped through one assertion.
