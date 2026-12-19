# Lookups

A read is named for what it returns, and the key it reads by is its
parameter, never a word of its name.

## One key

A read by one key takes the bare noun and the parameter names the key:
`UserByName(name)` is `User(name)`, `RecentSessionsFor(name, since)` is
`RecentSessions(name, since)`. A one-key read standing on a public list form
keeps its bare name and makes the list's request in private:
`go:pkg/netbox.Client.Site` reads NetBox's name-filtered list itself, with no
`SitesByName` beside it.

A lookup inside a list the caller already holds is a method of the list's
collection type, named for what it returns:
`go:pkg/netbox/interface_list.List.Interface`,
`go:pkg/netbox/internet_address_list.List.Address`.

## A role

Where one kind of key plays two roles, the plain meaning keeps the bare word
and the other role becomes a qualifier: a post is its author's, so
`Posts(author)`, and the ones someone reviewed are `ReviewedPosts(reviewer)`.
A grouping says what it holds rather than what it is keyed by.

## A set

A read by one key, taken once or as a set, keeps the bare noun for the single
read and names the set read for the map it returns:
`go:pkg/tool/goclauded/store.Store.Labels` beside
`go:pkg/tool/goclauded/store.Store.SessionLabels`, each session's labels.
Folding them hands every single caller a map to dig in.

## A key for something else

A read whose second key names a different resource is two reads. Confluence
keys a page's children by the parent's identifier alone,
`go:pkg/atlassian/confluence.Client.ChildPages`, and a caller holding a space
and a name reads the parent first with `SpacePage`. A read that quietly
fetches more per result - each child again, with its body - is split the same
way, so the caller who needs it pays where it shows.

## Searches and selections

A contains-search is named for itself: `go:pkg/netbox.Client.SearchDevices`
beside mattermost's `SearchUsers`. Two store reads selecting and ordering
differently stay two, each named for what it selects, and share their select
and scan in one private read:
`go:pkg/tool/gomemoryd/store.Store.ListIncidentRelations`, the edges with
either end in a set, beside `ListRelations()`. An empty selector meaning every
row is in-band signalling, not a fold.

A collection read by more than one criterion is `query.md`.
