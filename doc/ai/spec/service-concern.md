# Service concerns

A concern says that something is so and that the next move is the operator's: a
merge request open too long, an update to install, a thing to name. A daemon
computes its concerns from what it already knows, and one is gone once it is
resolved. Read this before giving a daemon its first concern or a new kind.

## What makes one

- **It asks for a deed or a decision.** A reading that leaves nothing to do is
  a metric.
- **An alert already covering the trouble is enough.** The daemon does not
  raise it a second time.
- **It cannot be set aside.** One that lingers is drawn wrong, or its source
  needs a tighter rule.
- **The deed stays with the daemon**, on its own page behind whatever login
  that page has. What collects concerns only reads them.

`go:pkg/service_concern/concern.Concern` carries a kind, a subject, a reason,
the time it began and a link. The reason names the subject, because a collector
lists reasons alone: `reboot alfa`, not `due for a reboot`. The link leads to
where the deed is done, the daemon's own page or the upstream's. The kind is a
noun in snake case (`stale_request`) and a constant in `<path>/constant/`; it is
a metric label, so it is frozen once deployed.

## Giving a daemon concerns

The service has a `go:pkg/service_concern/concern_tracker.Tracker`, built with
each kind and the minimum age a concern is reported from:

```go
concern_tracker.New(
	clock,
	page,
	concern_tracker.WithKind(constant.StaleRequest, constant.StaleAge, names...),
)
```

The names are the kind's sources, for a kind read from several places such as
GitLab instances or clusters. A kind without any has one,
`go:pkg/service_concern/constant.EmptySource`. A worker reads each source and
passes its concerns to `Tracker.Put`, or the reason it failed to
`Tracker.Uncheck`. `Tracker.Report` builds the
`go:pkg/service_concern/concern_report.Report` from memory, oldest concern
first, and `Run` registers the tracker:

```go
m.TrackConcerns(d.Service().ConcernTracker())
```

Where the upstream has no time for the start of a concern,
`go:pkg/service_concern/start_time_store.Store` stores the time a subject was
first seen in the table `concern_start` and deletes the row once the subject is
gone (`TestStartTimePreservedUntilSubjectGone`). The daemon's migration calls
`go:pkg/service_concern/migrate.AutoMigrate`. `Put` deletes every subject
missing from its list, so a daemon calls it only after a complete read.

`go:pkg/metric.Metric.TrackConcerns` exports `service_concerns{kind}`, zero
included, and `m.Mount` then serves the report as JSON on `route:/concerns`
beside `route:/metrics` (`TestConcernsReadBesideMetricsByClient`). A daemon
without concerns has neither. Both read the report on each request, so it never
calls a peer: a worker reads the peer and the report shows what the worker last
read.

The series is how a daemon is found. Whatever scrapes the fleet already knows
every address, so a collector needs no list of its own and reads the sentences
from the scrape target's address through
`go:pkg/service_concern/concern_client.Client`.

The metric port has no login, so a concern's text is readable by anyone who can
reach that port. It contains nothing that must stay behind one.

## A kind that could not be checked

An empty report means nothing was found, so a kind the daemon could not check is
named with its reason through `Tracker.Uncheck`. Its count is then left out
rather than exported as zero, and `service_concern_unchecked{kind}` is 1
(`TestCollectorCountsEachKindAndLeavesUncheckedOut`). A kind is unchecked before
its first read as well as after a failed one, and with several sources the
reason starts with the source's name. Concerns from the last good read stay in
the report beside the reason (`TestTrackerOutagePreservesLastConcerns`).
`Tracker.Loaded` is true once every source has been read, for a clock that runs
more often until then.
