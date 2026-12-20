# Daemon ownership

What is still open in bringing every daemon to the shape the specs set: one
owner per daemon (`service-tool/daemon.md`; `lifecycle.md`), answers by class
(`error-handling/`), guarded peers (`error-handling/infrastructure.md`,
Peers), one daemon client with a full face and mock (`generated-api.md`, The
daemon client), and the tests that hold them (`testing/`). How the work is
done is `../runbook/refactor.md`. A consuming repository keeps its own daemons'
open work in a seed of its own. An item leaves this seed when it is done.

## Order

One context tree per process: every context descends from the root `main` makes
(`entrypoint.md`), so nothing outside `go:pkg/interrupt` calls
`context.Background()` or `context.TODO()`; reads and writes follow
`error-handling/infrastructure.md` (Peers). Each step is surveyed first and
proven by a cancelled-caller test against a double that refuses a done context
(`../runbook/refactor.md`, Prove). What is left:
`grep -rn 'context.Background()\|context.TODO()' --include=*.go pkg | grep -vE '_test.go|/unit/|/integration/|/example/|/testdata/|/generated/|pkg/interrupt/'`

1. Workers cancel under their parent: `go:pkg/face.Worker`'s `Start(x)`
   receives the root through `lifecycle.Run(x)`, and a worker opens a
   `go:pkg/lifecycle/cancel_scope.Scope` on it in `Start` and cancels it in
   `Close`, which also holds for a worker never started - the peer guard and
   the connection supervisor do (`TestCancelledStartStopsGuardProbing`,
   `TestCancelledStartEndsSupervisor`). Still building
   `WithCancel(context.Background())` in `New`: the provision runner, the
   operation clock (whose `Poll` takes the caller's context), the watchers and
   consumers, and mint's runners, whose detached work is refused before `Start`
   as after `Close`; a browser connection and a tunnel follow once they start
   under a worker. `Close` stays the worker's own stop: tests and starters
   outside the lifecycle close workers whose context is still live. The ones
   needing more than a parent:
   - chat mattermost's `New` looks up its team and opens its websocket while
     it is built, and panics on a failed dial, so gomattermostd's start-up
     wait never retries; the lookup moves to first use and the socket to the
     lifetime
   - discord's `Close` waits on its session's lifetime
   - gomattermostd's watcher looks itself up and re-indexes in `Start`, and its
     service flushes what it drained at close, all on `Background()`
   - the bubbletea monitor's claims, its fetch command, its browser keypress
     and its `Init` starting the supervisor want the program's lifetime: the
     model
     takes it when built, the program runs under it, and a claim's write
     finishes under `WithoutCancel`
   - the loggers telegram's `NewEnvironment`, the bubbletea monitor's `New`
     and the model-context server's `Serve` build before any caller hands
     them a context
   - gosproutd's seed watcher reads commit times in its own goroutine on
     `context.Background()` until it has a lifetime
   - children a worker owns start on an explicit `context.Background()` and
     are stopped by their owner, not by a context: the drain interrupts the
     apply runners' terraform, ansible and git and goagentd's runs, and
     goprocessd's supervisor stops its processes in its `Close`. With a parent
     they take `context.WithoutCancel` of it, never a context that kills them
     (`TestRunUnderWithoutCancelOutlivesItsCaller`)
   - the telemetry recorder posts its record on `context.Background()`; under
     the root it posts with `WithoutCancel`, so an interrupted run is still
     recorded
   - the lifecycle's web server shuts down gracefully on `Background()` in its
     `Close`; with a parent it shuts down under `WithoutCancel` of it, and
     its requests' contexts descend from the root (`BaseContext`), so stop
     ends what `layout.HandleServerSideEvent` streams - today an open live
     view holds godashboardd, goladybirdd, gomonitord and godarwind for the
     whole shutdown timeout
   - goladybirdd's `daemon.New` subscribes to the browser's events on
     `Background()` while it is built; the subscription moves to its start
   - goprocessd reads a process's environment file through `/bin/sh` on
     `Background()` (`environment` `eval`, `exported`); it takes the start's
     context
   - the browser clients' own lifetimes: firefox's read loop and send,
     ladybird's launch, open, sessions and read loop, chromium's `New`
2. Call-site roots without a lifetime: monitor/coder's `echo` makes each
   message's timeout from `context.Background()` rather than from its
   connection, and `face.Reporter.CaptureException` takes no context, so the
   memory reporter passes `Background()` to its `Capture`
3. `go:pkg/relational`'s handle stores one context for every query, the same
   pattern as a client's. Every store method takes its caller's context down
   to `database/sql`'s `Context` calls - 139 importers, in waves by store
   family
4. A goanalyze check refusing `context.Background()` and `context.TODO()`
   outside `go:pkg/interrupt`, installed once this repository and its
   consumers read zero; tests take `t.Context()`. It has to catch the roots a
   library hides - go-openapi's `New…Params()`, a bare `&…Params{}` and `nil`
   params all reach the transport on `Background()`, as the NetBox generated
   client's defaults do - and let through the SQLite zone's `Begin`,
   `Prepare`, `Exec` and `Query`, legacy `database/sql/driver` methods that
   delegate to their context twins, and the analyzers' own testdata. Test code
   outside `<path>/unit/` - the browser and repository testers, chromium's and
   Mattermost's doubles, ollama's skip check - takes the test's context like
   any test, rather than being exempt
5. Selection rides on the MCP session of the legacy protocol versions.
   Protocol version 2026-07-28 drops protocol-level sessions, so moving to it
   needs another home for the choice

## Off the full shape

- One-row lookups onto `go:pkg/relational.FindOne` and `FetchOne`
  (`database.md`, Stores). A goanalyze restricted call on `First` and `Take`
  holds the rule once this repository and its consumers reach zero. What is left
  in a repository:
  `grep -rnE '\.(First|Take)\(' --include=*.go pkg/tool/*/store | grep -v _test.go`
- golinkaced's mock still answers stubs; it takes gosublimed's shape and a
  shared-answers test. `pkg/linkace`'s `Format` methods are reached only through
  reflection, which `deadcode` counts as live, so they wait for the reference
  count of exported declarations
- Mock methods answering `nil, nil` where the client returns a value, each
  gaining state when a test needs it: the NetBox mock's
  (`grep -l 'return nil, nil' pkg/netbox/mock_client/*.go`), which also gain
  the `Failure` check and the per-method one through
  `github.com/funtimecoding/soil/pkg/failure`; `FieldMap`, `User` and
  `MetaIssueType` of the Jira mock
  (`github.com/funtimecoding/soil/pkg/atlassian/jira/mock_client`); and `Post`,
  `PostDefault`, `Reply`, `SubmitDialog`, `Team`, `UpdateChannelHeader` and
  `UploadFile` of the Mattermost mock
  (`github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client`)
- Most of the Proxmox mock's methods ignore `SetFailure`, many of
  `github.com/funtimecoding/soil/pkg/gitlab/mock_client`'s never consult its
  `Failure`, and
  `RequestPowerState`, `ScreenService`, `ScreenSettings`, `Consent`, `Setup`,
  `EnableListener` and `EnableScreenService` of
  `github.com/funtimecoding/soil/pkg/band/mock_client` ignore it too - each
  gains it when a test needs it
- gosecretd's `Merge` and `Remove` read the whole secret and put it back, so
  two writers at once can lose a key; KV v2's `Patch` merges on the server

- `unguarded_peer` reads only clients a package already holds beside a guard,
  so a peer that was never guarded is invisible to it - a clean run says every
  guarded peer is called inside its guard, not that every peer has one
- A pointer answered `nil, nil` by a mock is mechanically detectable; a
  goanalyze check on mock methods would replace the list above
- Upstream clients: client-go answers GitLab's 404 with a sentinel, so
  pkg/gitlab's not-found carries "Not Found" rather than GitLab's message;
  pkg/gitlab retries a 429, a 5xx and a refused dial five times with backoff -
  about 12 s for a refused dial - before the error reaches a caller (gogitlabd
  builds with one retry, its guard owning anything longer);
  pkg/gitlab's `Jobs` deletes
  old pipelines from inside a read when `AutoCleanup` is set
- Upstream clients that drop the context: opsgenie-go-sdk-v2's `Exec` discards
  what `req.WithContext` returns, so a cancelled caller's call still goes out -
  its issue 126 and fix PR 125 have been open since 2023, and Opsgenie's
  support ends on 2027-04-05, so gobserve's alert check moves to Jira Service
  Management's operations API before then, or goes. `gowebdav` builds every
  request without one; only the nextcloud example uses its file operations,
  and if they reach production the fix is soil's requester, which already
  speaks WebDAV
- The flat CLIs (godownload, goclean, goffrelay, gosed, gocommit, gowait,
  gograph, gomcp, goreach, gomattermost) could move onto cobra for one way to
  build a command line and `terminal_tester.Runner` for all of them, after a
  survey of their callers and of whether `argument.Instance` and cobra read
  flags and positionals the same way
- A downstream daemon's 500 is captured twice, by the daemon and again by
  the caller reading it as `unexpected` - every daemon-to-daemon client,
  most often on clocks over a peer (goclauded's `Reconcile` against goqueryd,
  `PollMemory` and `DeliverImpressions` against gomemoryd). How many
  captures one 500 makes there is unmeasured
- goclauded's and gosproutd's watchers are file-event streams with a sweep, not
  clocks, and stay as they are
- A Mattermost that accepts the socket and stalls the handshake holds a
  connection supervisor's `Close` up to gorilla's 45 s `HandshakeTimeout`;
  gomattermostd's
  watcher looks up an event's author over the client inside the socket's
  callback

- Upstream statuses are classified in three shapes -
  `go:pkg/web/refusal.Table`'s `With`, the requester's `WithStatus`, and
  hand-written switches in `go:pkg/proxmox/refusal_transport` (403 and the
  body-dependent 500s), `go:pkg/gitlab`'s `wrapError` (412) and
  `go:pkg/openbao/refusal.Classify` (503 only) - and why a client deviates from
  the default rows is written nowhere. A client classing a 403 `forbidden`
  claims its upstream's 403 is about something the caller chose, the one case
  `external-api.md` allows:
  `grep -rn 'ForbiddenClass\|StatusForbidden:' --include=*.go pkg | grep -vE '_test.go|pkg/errors/|/refusal/(new_daemon_table|classed)\.go'`.
  One classification point per client through the table, `WithRefusal` where the
  body changes the meaning, and each deviation pinned by a test carrying the
  upstream's real answer, as `go:pkg/proxmox/unit`'s refusal test does
- The ladybird client does not survive its socket dropping:
  `go:pkg/browser/ladybird`'s `readLoop` returns on a failed read and tells no
  one, so a request in flight waits out `LadybirdSendTimeout` and answers
  `timeout` rather than `dropped`, and later writes fail with the socket
  library's closed-connection error, which `go:pkg/errors/connection.Classify`
  likely does not know (its `kind` names neither `net.ErrClosed` nor a websocket
  close). goladybirdd's guard reads only what `Classify` knows as an outage, so
  each such call is captured as unexpected. A probe first - a `Drop` on
  `pkg/browser/unit/bidi_server` - to see what the client returns. `Open`
  panics on a failed dial
- `go:pkg/browser/chromium/protocol`'s `run` hands back what `chromedp.Run`
  returns mid-call unclassified, where a client returns classified errors
  (`external-api.md`, Translate at the boundary); only its dial (`dialFailure`)
  and its own timeout are classified. A dropped socket is likely one
  `connection.Classify` knows, but no fake DevTools server exists to show it -
  the chromium tests have only a closed port. gochromed's `readyState`, behind
  `tab_state`, calls the page around the guard, so a dead browser seen there
  answers captured and does not open the guard; whether that is meant is open
- Unguarded peers: goterraformd hands its in-cluster Kubernetes client to the
  runner without a guard; goclauded's usage browser (`MonitorUsage`) has none,
  and its calls (`ClickRefresh`, `OpenWeek`, `ReadUsage`) return no error
- Surfaces holding more than their services: gobserved's REST, web and MCP
  hold the shared history `reader` over its store - deliberate, so two daemons
  answer alike, but a store reached around the service; gogated's web holds
  the OIDC client; goclauded's REST server is handed the logger
- gosproutd's MCP checks a decision's understanding, looks up a seed by name
  and bounds a position before calling the service, and `Clear`,
  `SetPosition`, `Reorder` and `Seeds` return no error, so a store failure
  panics inside them
- goansibled's `unit` package builds its fixture with `git init`, `clone` and
  `push` (`service_tester.New` through its `fixture`), which crosses the line
  `test-placement.md` draws for `<path>/unit/`

## Untested

- The Jira client speaks only HTTPS to a host it trusts, so a test builds one
  but none reaches it past the handshake. Nothing proves a
  context reaches go-jira or go-atlassian, which board and service desk call
  through - only the basic transports are proven
  (`TestCancelledCallerNeverReachesConfluence`,
  `TestCancelledCallerNeverReachesJira`) - and nothing holds the locks on
  `FieldMap` and `IssueOption` against concurrent first calls under `-race`
- Tests still pick a guard as `Workers()[i].(*peer.Guard)`, by index and without
  a checked assertion - soil's service and peer tests; a table expecting
  `OutageElsewhere` passes with the wrong index, since a healthy guard never
  opens. Each moves to `go:pkg/web/outage_tester.Tester.Guard`, which looks the
  guard up by peer name. What is left in a repository:
  `grep -rlnE 'Workers\(\)\[|\[len\([a-z]+\) ?- ?1\]' --include=*.go pkg/tool/*/unit`;
  a pick of the last worker is the same pick by position - the outage servers of
  goterraformd and gosaltd close the runner that way, and gogitlabd's daemon
  test its clock
- goterraformd's `PostTrigger` rests on `Guard.Write`'s proof alone; its
  `guarded` is unreachable from a test
- goterraformd's downstream guards and goansibled's inventory guard: nothing
  proves the probe loop brings a peer back after a hold-off. Both build
  their guards at the default backoff, so such a test waits out
  `ProbeMinimum`
- Leak tests that cannot see a client left open: gosaltd's master client
  (the master never answers, so no connection is held), and the SSO client
  in godirectoryd, goraidd and gocertificated (it starts nothing until used)
- Clock wiring: gogitlabd's `Refresh` clock, gomemoryd's `Reconcile` (the
  goqueryd mock's records are read unlocked while a tick runs)
- gopostgresd: a refusal surfacing while rows are read (needs a live
  database). gomemoryd: its profile search branch has no failure test of its
  own, and `go:pkg/tool/gomemoryd/importer.Import` has no caller but its test
- goproxmoxd: two handlers are tested per class, and `error_answer` checks
  the shape of the other branches but not that each is present. PVE's
  refusal texts are fixtures, so only a live call would show an upgrade
  rewording them; 595, 596 and 599 stay captured until a second node exists
- gogated's admin pages (a served test needs a signed-in SSO session);
  gosproutd's worker setup under recovery (only exhausting file descriptors
  makes `fsnotify` fail); MCP session end clearing the selection in the
  daemons using `WithSessionEnd` (the hook is tested in
  `github.com/funtimecoding/soil/pkg/generative`)
- goaudit does not see a client built inside the daemon's `Mount`, or a
  worker `Close` unsafe twice
