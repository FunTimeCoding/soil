# Daemon ownership

What is still open in bringing every daemon to the shape the specs set: one
owner per daemon (`service-tool/daemon.md`; `lifecycle.md`), answers by class
(`error-handling/`), guarded peers (`error-handling/infrastructure.md`,
Peers), one daemon client with a full face and mock (`generated-api.md`, The
daemon client), and the tests that hold them (`testing/`). How the work is
done is `../runbook/refactor.md`. A consuming repository keeps its own daemons'
open work in a seed of its own. An item leaves this seed when it is done.

## Order

1. Every call carries its caller's context to the transport
   (`error-handling/infrastructure.md`, Peers), with `context.Background()`
   only at the roots: `main`, `Run`'s `Wait`, a constructor that dials, a
   worker's own lifetime, a final drain from `Close`, a process's
   `go:pkg/interrupt.Context`. A peer read passes the context it was given; a
   peer write that must finish once begun - a notice, a pulse, a power change,
   a saved record - goes through the guard's write form. It lands in four steps,
   each a wave per daemon, proven by cancelled-caller tests against a double
   that refuses a done context, as a transport does (`../runbook/refactor.md`,
   Prove); a consuming repository keeps its own waves in its own seed:
   1. Clients: every peer client method takes the context - goclauded's daemon
      client does; the upstream clients still taking none are under Off the
      full shape
   2. Clocks: no clock here uses `NewEvery`, and goproxmoxd's worker and
      reconciler and gosaltd's key sync tick on `pkg/worker`; the hand-rolled
      loops left are under Off the full shape
   3. Services, outside in: a placeholder threaded through every call site gets
      its second pass in the tests too, as `t.Context()`. The command-line tools
      follow in grouped waves, each surveyed first, with the root in place
      (`entrypoint.md`). A Run function's `_ *cobra.Command` takes its letter
      (`naming/local-variables.md`), passing `o.Context()`; a helper below it
      takes the context as a parameter; a flat-flag tool's `Run` takes the root
      from `main`. No write needs `WithoutCancel` on this side, since the daemon
      a command calls finishes its own. A wave's proof runs one command through
      `go:pkg/terminal/terminal_tester.Runner`'s `RunCancelled` against a double
      that refuses a done context
      (`TestInterruptedLogCommandNeverReachesGobserved`). All four CLI waves are
      done; what is left in `pkg/tool` is the daemons' -
      `grep -rn 'context.Background()' --include=*.go pkg/tool | grep -vE '_test.go|/unit/|/generated/|logger.New'`
   4. One root per process is in (`lifecycle.md`); left beside it:
      gomattermostd's flush at close still runs on `Background()`, since its
      daemon never sees the root. Every stop of a daemon serving MCP waits the
      web server's five-second shutdown out ("shutdown timed out, forcing
      close") on streams that never end, and goprocessd's SIGKILL after 10 s
      comes before the lifecycle's 25 s drain deadline
   5. One context tree per process: every context descends from the root
      `main` makes, so nothing outside `go:pkg/interrupt` calls
      `Background()`. The library pass, each part surveyed first:
      1. The root comes first in every `main`: `interrupt.Run` or
         `RunDaemon` wraps the whole body, the instrument and
         `argument.CobraExecute` take its `x`, and soil's examples take it
         as a parameter. Left: mint's examples, and the loggers in
         constructors no caller hands a context yet - telegram's
         `NewEnvironment`, mint's `session_label.Database`, godarwind's
         `Install` and `LoadConfiguration`, the bubbletea monitor's `New`
         and the model-context server's `Serve`, which go with part 4.
         Lint's own testdata keeps its `Background()` on purpose
      2. Clients storing a context made in `New`: each method takes the caller's
         context and the field goes. Done: confluence (a dead field), ansible,
         gmail, kestra, hetzner, chroma, ollama (whose stream also stops sending
         on cancellation), prometheus with alertmanager, and github, whose token
         now goes through go-github's own option instead of oauth2
         (`TestInterruptedSummaryNeverPromptsModel`,
         `TestInterruptedRefreshNeverQueriesPrometheus`,
         `TestInterruptedLatestNeverListsRepositories`). A guard closure calling
         one passes the guard's `y`, never the outer `x`. A test that starts a
         worker and closes it at once only passed while the tick ignored
         cancellation; it runs one tick with `Poll`. opsgenie takes the caller's
         context too, and its team keys wait for the first `TeamMap(x)` instead
         of fetching teams at construction (`TestTeamKeysWaitForFirstCall`), but
         its SDK drops every context: `Exec` discards what `req.WithContext`
         returns, reported upstream as opsgenie-go-sdk-v2 issue 126 with fix PR
         125, both open and unmerged since 2023. The official Swagger 2.0 spec,
         opsgenie-oas, last changed in 2021 and has no services, deployments or
         logs. Opsgenie's support ends on 2027-04-05, so neither a fork nor a
         generated client is worth it; gobserve's alert check moves to Jira
         Service Management's operations API before then, or goes.
         `pkg/generative/model_context_client` is a test client and calls on its
         test's context; the SDK detaches the session from the context `Connect`
         is given, so the handshake's context never cuts it short. Left:
         discord, whose `Close` waits on part 4. `pkg/web`'s authorization is
         discovery, part 3's
      3. Methods making their own. Done: `pkg/web`'s OIDC discovery,
         client-credentials and refresh-token authorizers, and Microsoft
         Graph's token, with `face.Renewable.Renew(x)` (`http-client.md`,
         Building, for the cached token source and the rotating refresh). A
         recount on 2026-12-17 left 99 production sites across both repos.
         salt's session `Renew(x)` too: the requester finds `Renewable` by a
         runtime assertion, so the face change had quietly dropped it, and
         `TestRenewingAuthorizersStayRenewable` now pins every
         implementation. The requester's doing methods take the call's
         context first and a request carries none (`http-client.md`,
         Building); a type-aware rewriter moved every chain's `WithContext`
         into its call across both repos, and the requests that never had a
         context now pass an explicit `context.Background()` at the call,
         visible instead of defaulted. Done since: the gitlab and sentry
         checks, the vulnerability check's fixer (a function field, so its
         type takes the context), and aptly with debian install and goupload -
         aptly's upload then add converges on a rerun, so it needs no marker.
         Loki, Docker Hub and ArgoCD followed, with gobserved's Loki helper and
         godashboardd's ArgoCD closure now passing the guard's `y`
         (`TestInterruptedAlertLogsNeverReadLoki`,
         `TestInterruptedRefreshNeverReadsArgocd`). Then the authorization
         pair and file download: the code exchange takes the request's
         context, not `WithoutCancel` - nothing it returns outlives the
         request, so finishing it for a gone browser would only spend the
         code; the callback server lives as long as gmail's token flow, takes
         that as its parent, and its wait stops on cancellation; file
         download's `Save` already renames a complete `.part` into place, so
         a cancelled download leaves nothing
         (`TestInterruptedFileDownloadLeavesNoFile`). A batch's vet and tests
         reach every tree its callers and tests live in - `pkg/system/unit`
         and mint's Loki integration test were missed once, and a whole-repo
         vet under every tag caught them. The next batches, one area each:
         nextcloud (2), pushover, fritz, n8n and technitium, ladybird (2,
         likely part 4), and two examples. The bubbletea monitor's claims go
         to part 4 as a program lifetime. `system/run` starts its child with
         `exec.CommandContext` only when given a context, and the
         vulnerability scan's `govulncheck` gets none; its 62 users want a
         survey of their own. Three constructors
         call the network and move it to first use: jira's `New` with its
         `User` probe, chat mattermost's `New` with its team lookup and its
         websocket, which goes with part 4, and `mattermost_notifier.New` with
         its channel lookup. Stored contexts the 5.2 survey missed: the
         kubernetes client and the authorization callback. The SQLite
         zone's `Begin`, `Prepare`, `Exec` and `Query` stay: they are the
         legacy `database/sql/driver` methods delegating to their context
         twins, which `database/sql` calls instead
      4. Lifetimes take their parent: peer guards, the provision runner,
         browser connections and the hand-rolled loops each build
         `WithCancel(parent)`, still cancelled in their own `Close`. A signal
         reaches them with the root, a little before `lifecycle.Close` does
      5. `pkg/relational`'s handle stores one context for every query, the
         same pattern as a client's. Every store method takes its caller's
         context down to `database/sql`'s `Context` calls - 139 importers,
         in waves by store family
      goterraformd's `PostTrigger` rests on `Guard.Write`'s proof alone; its
      `guarded` is unreachable from a test
   6. A goanalyze check refusing `context.Background()` and `context.TODO()`
      outside `go:pkg/interrupt`, installed once this repository and its
      consumers read zero; tests take `t.Context()`. It must catch the
      roots a library hides as well: go-openapi's `New…Params()`, a bare
      `&…Params{}` and `nil` params all reach the transport on
      `Background()`, the way alertmanager's did. Every wave vets under
      each build tag the repository uses - `browser`, `ci` and `local` here,
      `alerting` and `quality` beside them in its consumers
- The flat CLIs (godownload, goclean, goffrelay, gosed, gocommit, gowait,
  gograph, gomcp, goreach, gomattermost) could move onto cobra for one way to
  build a command line and `terminal_tester.Runner` for all of them - a
  separate change, after a survey of their callers and of whether
  `argument.Instance` and cobra read flags and positionals the same way
2. A token missing a privilege, met by work no caller started, reaches no one:
   `go:pkg/worker`'s `Poll` and the per-daemon copies beside it capture only
   what `go:pkg/errors/classify.Reportable` says, which keeps `forbidden` quiet,
   and log a line instead. That is a condition, not a fault, so it closes
   through peer metrics - a series per guard by class, and an alert on
   `forbidden` - and the reporters keep `Reportable` for faults. Once those
   alerts stand, the log line beside each goes and the copies fold into one
   helper. The sites:
   `grep -rln 'classify.Reportable' --include=*.go pkg | grep -vE '/(server|model_context|web)/|_test.go'`
   (`go:pkg/generative/mark/response` is MCP's own answer and stays)
3. Selection rides on the MCP session of the legacy protocol versions.
   Protocol version 2026-07-28 drops protocol-level sessions, so moving to
   it needs another home for the choice

## Off the full shape

- One-row lookups onto `go:pkg/relational.FindOne` and `FetchOne`
  (`database.md`, Stores). A goanalyze restricted call on `First` and `Take`
  holds the rule once this repository and its consumers reach zero. What is left
  in a repository:
  `grep -rnE '\.(First|Take)\(' --include=*.go pkg/tool/*/store | grep -v _test.go`
- golinkaced's mock still answers stubs; it takes gosublimed's shape and a
  shared-answers test. `pkg/linkace`'s `FromDaemon` converters went once the
  downstream repositories were ruled out as callers; its `Format` methods are
  reached only
  through reflection, which `deadcode` counts as live, so they wait for the
  reference count of exported declarations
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
  pkg/chat/mattermost's `New` panics and dials, so gomattermostd's start-up wait
  never retries; pkg/gitlab's `Jobs` deletes
  old pipelines from inside a read when `AutoCleanup` is set
- A downstream daemon's 500 is captured twice, by the daemon and again by
  the caller reading it as `unexpected` - every daemon-to-daemon client,
  most often on clocks over a peer (goclauded's `Reconcile` against goqueryd,
  `PollMemory` and `DeliverImpressions` against gomemoryd). How many
  captures one 500 makes there is unmeasured
- `github.com/funtimecoding/soil/pkg/worker`'s `NewEvery` has no caller left in
  this repository or its known consumer; it goes once every consumer reads
  zero (`grep -rn 'worker.NewEvery(' --include=*.go pkg`), since its operation
  never receives the clock's context and a peer read in flight would hold
  `Close` until the peer's own timeout. A clock's operation takes the tick's
  context: a peer read passes it, a peer write takes `context.WithoutCancel`
  of it
- Upstream clients whose calls take no context, so a guard handed one cannot
  pass it on and a cancelled caller still makes the call: GitHub's
  `Repositories` and `LatestRuns`, Alertmanager's `Alerts`, Prometheus's
  `Query`, Argo CD's `Applications` and Nextcloud's usage `Fetch` - each guard
  call already carries its caller's context, waiting for the client to take
  it
- Clocks outside `pkg/worker`, each a `time.NewTicker` loop of its own:
  goatlasd's and goqueryd's workers and goclauded's gauge already hand their
  operation their own lifetime context, so moving them is one way to build a
  clock, not a fix. gogitlabd's worker polls faster while a pipeline is
  active, an interval `pkg/worker` does not offer yet; its digest notices pass
  `context.Background()` to the shared notifier. goclauded's and gosproutd's
  watchers are file-event streams with a sweep, not clocks, and stay as they
  are
- A Mattermost that accepts the socket and stalls the handshake holds a
  hold's `Close` up to gorilla's 45 s `HandshakeTimeout`; gomattermostd's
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
  panics inside them - its B loop
- goansibled's `unit` package builds its fixture with `git init`, `clone` and
  `push` (`service_tester.New` through its `fixture`), which crosses the line
  `test-placement.md` draws for `<path>/unit/`

## Untested

- The Jira client has no test seam: `jira.New` dials `User` and wants a
  trusted host, so no test outside the package builds one. Nothing proves a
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
  `grep -rln 'Workers()\[' --include=*.go pkg/tool/*/unit`
- goterraformd's downstream guards and goansibled's inventory guard: nothing
  proves the probe loop brings a peer back after a hold-off. Both build
  their guards at the default backoff, so such a test waits out
  `ProbeMinimum`
- Leak tests that cannot see a client left open: gosaltd's master client
  (the master never answers, so no connection is held), and the SSO client
  in godirectoryd, goraidd and gocertificated (it starts nothing until used)
- Clock wiring: gogitlabd's `Refresh` and `Entries`, gomemoryd's
  `Reconcile` (the goqueryd mock's records are read unlocked while a tick
  runs)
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
