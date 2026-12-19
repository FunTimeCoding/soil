# Queries

A collection read by more than one criterion takes one read and a query, never
a method per criterion: `go:pkg/tool/gogated/store.Store.User` takes
`user_query.New().Mail(m)`, `.Identifier(id)` or `.Directory(d)` where three
reads stood. Two kinds of key on one collection - who subscribed and to what -
are criteria too, not roles; an in-memory index is no exception
(`go:pkg/atlassian/jira/field_map.Map.Field`).

## The query

The query is its own package beside the reader's types:
`<tool>/types/<entity>_query`, or a library's `<domain>/types/<entity>_query`
(`go:pkg/tool/gogated/types/user_query.Query`). It is built with `New()` and one
setter per criterion, each replacing the one before, so a query never carries
two. A value that only narrows where a criterion is unique is a scope setter and
combines: a channel's team
(`go:pkg/chat/mattermost/types/channel_query.Query.Team`), an issue's
organization. The criterion is a typed constant in the domain's `constant`
package, `constant.UserMailCriterion`.

The reader takes the query back through `Criteria()`, a copy of its
`Selection` struct by pointer, and dispatches each criterion to its own branch
or private matcher (`go:pkg/measure/registry.Registry.Language`). A query
naming no criterion is refused with a validation error, or finds nothing where
the reader returns no error. A criterion two results share is refused as
ambiguous rather than answered with the first.

## The remote's own keys

Where the service names its keys, the query takes those: GitLab reads a project
by identifier or by `path_with_namespace`
(`go:pkg/gitlab/types/project_query.Query.Path`), Sentry an issue by its short
identifier through its own `shortids` endpoint
(`go:pkg/errors/sentry/types/issue_query.Query.Short`). A search posing as a
lookup - a name search filtered for one result - goes, and behaviour is not
kept for its own sake.

## One return type

One read returns one type: ours where we wrap the library's, else the
library's. `Must…` forms stay and take the query. A cache takes the query its
remote read takes, one meaning for each criterion in both
(`go:pkg/chat/mattermost/user_map.Map.User`); a mapping of ours the remote does
not know, such as an alias, sits beside the cache as its own read
(`go:pkg/chat/mattermost/user_map.Map.Username`) and is resolved before the
query.

## Over REST

Reads of one collection by name, by cursor and by identifiers are one
operation taking exactly one selector, refusing none or two with a 400:
gobserved's `GET /api/history`, goalertlogd's `GET /api/alerts`. A route whose
name lies about what it does goes when nothing calls it, and the real one
takes the name.

## List filters

A list read narrowed by optional criteria takes a filter built the same way:
`<entity>_filter` beside the reader's types, `New()` and one setter per
narrowing, but the setters combine rather than replace, and nothing set means
every row - said by setting nothing, never by an empty value
(`go:pkg/tool/goatlasd/types/workload_filter.Filter`). Its `Selection` holds a
pointer per narrowing, nil where unset, which maps straight onto a generated
client's optional parameters. An edge sets only what it was given: a flag that
was passed (`Flags().Changed`), a REST parameter that is present, an MCP
argument that is not empty. A cap is one more setter
(`go:pkg/tool/gomaintlogd/types/entry_filter.Filter.Limit`), and a read bounded
at one end only takes that end as its narrowing
(`go:pkg/tool/gocertificated/types/certificate_filter.Filter.ExpiryCutoff`). A
contains-search stays a read of its own and requires its term
(`go:pkg/tool/goatlasd/service.Service.SearchWorkloads`).

## Tried and not taken

The primary key bare beside a role or key-first qualifier for the rest
(`MailOwner(mail)`), a typed key (`User(user_key.Mail(m))`), `Lookup<Key>`, a
value struct literal, and a criterion only one of a query's two readers
accepts.
