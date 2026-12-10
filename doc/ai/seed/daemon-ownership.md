# Daemon ownership

What is still open in bringing every daemon to the shape the specs set: one
owner per daemon (`service-tool/daemon.md`; `lifecycle.md`), answers by class
(`error-handling/`), guarded peers (`error-handling/infrastructure.md`,
Peers), one daemon client with a full face and mock (`generated-api.md`, The
daemon client), and the tests that hold them (`testing/`). How the work is
done is `../runbook/refactor.md`. A consuming repository keeps its own daemons'
open work in a seed of its own. An item leaves this seed when it is done.

## Order

1. Request contexts into the guarded services
   (`error-handling/infrastructure.md`, Peers): calls a caller starts still pass
   `context.Background()` to `go:pkg/peer.Guarded` or `Guard.Attempt` at each
   call, or inside the pooled helper, in gopnsensed, goproxmoxd and gosentryd,
   and in single calls - gomemoryd's profile reads, gosentryd's
   `DeleteIssue`, gosourced's memory retarget and goclauded's document pushes
   from `complete` and `summarize`. The work no caller starts keeps its own:
   godashboardd's refresh, gobatteryd's poll, gogithubd's worker, goterraformd's
   run targets, gomattermostd's monitor tick, notifier and watcher, gosaltd's
   runner, goalertlogd's recording tick and goclauded's reconcile and sweep.

   The surfaces hold `x` and the service methods take none. Below the guard,
   almost every callback discards its context because the upstream client's
   methods take none, so the library client gains `x` before its daemon
   threads one - a caller's context that stops at the guard only makes
   `Attempt` abandon a trial whose failure was real. goatlassiand, gobandd,
   gosublimed, goitermd, gogated, godirectoryd, gosaltd, gosecretd,
   gojellyfind, goladybirdd, gohabiticad, gochromed, gographd, golinkaced,
   gomattermostd and gonetboxd are done and are the shape to copy;
   `go:pkg/directory` is the one for an upstream library taking no context,
   dialing with `x` and closing the connection when the caller hangs up,
   `go:pkg/browser/ladybird` the one for a socket, writing with `x` and no
   longer waiting once it ends, and `go:pkg/browser/chromium` the one for a
   library whose context is its session - `scope.Within` runs a call on a
   child of the tab's context that ends with the caller, so hanging up aborts
   the action and leaves the tab. A token refresh keeps its own context, as
   `go:pkg/microsoft/graph`'s does: it rotates the refresh token before saving
   it, and a caller hanging up between the two would lose it. Work a caller
   and a tick both start takes the caller's context under `WithoutCancel` and
   the tick's own, as gomattermostd's monitor pass does. `New` dialing at
   construction keeps `Background` until construction takes a context, in
   `go:pkg/chat/mattermost` as in Jira. A library with a raw path beside its
   generated client proves each, as `go:pkg/netbox` does. Daemons sharing a
   library go in the sitting that converts it. A daemon goes in one sitting:

   - Survey: the client's methods and what each reaches, then its callers
     counted by receiver - the face's methods as well as the client's, under
     every build tag - in soil, mint and pine (`~/src/pine`, on its own soil
     pin, its newest commits sometimes on a second remote, so name the tree
     searched). A method nothing calls is a deletion to ask about; type-checking
     pine against the working soil through a copied modfile names any deleted
     method it still calls. With nothing to ask, the build follows the survey
     without a go
   - The library client first: each method takes `x` down to its transport,
     the face and the mock following, and a test at the transport that a
     cancelled caller never reaches the server, proven by an overlay that
     drops the context
   - Then the daemon: reads guard with `x`, and writes, several steps included,
     with `context.WithoutCancel(x)`, as godiscordd's do; a pooled helper takes
     `x` and hands its callback the context beside the client, and a helper that
     only hid the context from its callback goes
   - pine is not edited here: its calls take `x` when it next bumps soil

   The Jira client still holds two sub-faces no daemon calls - board and
   service desk, reached by pine and soil's examples - on the client's stored
   `context`, which goes once they take `x`, leaving `New`'s own `User` dial
   to decide what context construction takes. pine calls the twins through
   the face, so a twin keeps its place there. `CustomerIssuesBasic` prints a
   response and returns nothing, like the deleted `IssueV3` - count it in the
   service desk step
2. The daemon as owner in goanalyze: `unclosed_resource` was taught on a
   service owning what it built, so a test seam holding a daemon built from
   finished clients is not flagged. Nor does it see a release the
   constructor registered itself: a tester holding goclauded's test server
   and client, each closed by `t.Cleanup` inside the constructor that built
   it, is flagged unless the tester registers the release again. How the
   analyzer learns which type owns is not worked out; a case goes into the
   `unclosed_resource` testdata when it is
3. `gocheck audit --daemon` lists no daemon here, but no repository's
   `goaudit.yaml` sets `daemon: true`, so the check runs only when asked
4. goaudit's `error_response_on_non_500` allows 503 too, so its name no
   longer says what it checks; `missing_capture_fail` is met by
   `answer_message.go` too, yet its text still names `capture_fail.go`
5. Selection rides on the MCP session of the legacy protocol versions.
   Protocol version 2026-07-28 drops protocol-level sessions, so moving to
   it needs another home for the choice

## Off the full shape

- One-row lookups onto `go:pkg/relational.FindOne` and `FetchOne`
  (`database.md`, Stores): 23 gorm `First` calls outside tests, none
  `Take` - gogated 16, goclauded 3, and one each in godashboardd, goflightd,
  gomaintlogd and gosproutd. A goanalyze
  restricted call on `First` and `Take` holds the rule once this repository and
  its consumers reach zero
- golinkaced's mock still answers stubs; it takes gosublimed's shape and a
  shared-answers test. `pkg/linkace`'s `FromDaemon` converters went once mint
  and pine were ruled out as callers; its `Format` methods are reached only
  through reflection, which `deadcode` counts as live, so they wait for the
  reference count of exported declarations
- Mock methods answering `nil, nil` where the client returns a value, each
  gaining state when a test needs it: 58 of
  `github.com/funtimecoding/soil/pkg/netbox/mock_client`, which also gain the
  `Failure` check and the per-method one through
  `github.com/funtimecoding/soil/pkg/failure`; `FieldMap`, `User`, `Project`
  and `MetaIssueType` of the Jira mock
  (`github.com/funtimecoding/soil/pkg/atlassian/jira/mock_client`); and `Post`,
  `PostDefault`, `Reply`, `SubmitDialog`, `Team`, `UpdateChannelHeader` and
  `UploadFile` of the Mattermost mock
  (`github.com/funtimecoding/soil/pkg/chat/mattermost/mock_client`)
- Most of the Proxmox mock's methods ignore `SetFailure`, 29 method files of
  `github.com/funtimecoding/soil/pkg/gitlab/mock_client` ignore `Fail`, and
  `RequestPowerState`, `ScreenService`, `ScreenSettings`, `Consent`, `Setup`,
  `EnableListener` and `EnableScreenService` of
  `github.com/funtimecoding/soil/pkg/band/mock_client` ignore it too - each
  gains it when a test needs it
- gosecretd's `Merge` and `Remove` read the whole secret and put it back, so
  two writers at once can lose a key; KV v2's `Patch` merges on the server
- gopostgresd's backup create runs `pg_dump` through the `Dump` seam outside
  the instance's guard, so a dump during an outage fails on its own error path
  rather than answering `unavailable`, and does not open the guard
- A pointer answered `nil, nil` by a mock is mechanically detectable; a
  goanalyze check on mock methods would replace the list above
- REST and MCP still decide an expected error with no class differently: MCP's
  `go:pkg/generative/mark/response.AnswerMessage` honours
  `go:pkg/errors/classify.Reportable`, while REST's
  `go:pkg/errors/classify.Capture` skips only a caller-left error. No other
  expected error reaches REST today
- Upstream clients: client-go answers GitLab's 404 with a sentinel, so
  pkg/gitlab's not-found carries "Not Found" rather than GitLab's message;
  pkg/gitlab retries a 429, a 5xx and a refused dial five times with backoff -
  about 12 s for a refused dial - before the error reaches a caller (gogitlabd
  builds with one retry, its guard owning anything longer);
  pkg/chat/mattermost's `New` panics and dials, so gomattermostd's start-up wait
  never retries, and its face takes no context, so a caller's context stops at
  the guard - no hang-up or trace reaches a post; pkg/gitlab's `Jobs` deletes
  old pipelines from inside a read when `AutoCleanup` is set
- A downstream daemon's 500 is captured twice, by the daemon and again by
  the caller reading it as `unexpected` - every daemon-to-daemon client,
  most often on clocks over a peer (goclauded's `Reconcile` against goqueryd,
  `PollMemory` and `DeliverImpressions` against gomemoryd). How many
  captures one 500 makes there is unmeasured
- `github.com/funtimecoding/soil/pkg/worker`'s `NewEvery` wraps a
  `func() []error`, so `Close` cannot cancel a tick in flight the way `New`'s
  can. `NewEvery` retires into `New` daemon by daemon, each operation taking
  `x` and passing it to the peer it reaches - not wrapped at the wiring. What
  is left in a repository: `grep -rn 'worker.NewEvery(' --include=*.go pkg`
- A Mattermost that accepts the socket and stalls the handshake holds a
  hold's `Close` up to gorilla's 45 s `HandshakeTimeout`; gomattermostd's
  watcher looks up an event's author over the client inside the socket's
  callback
- godirectoryd's web submits show `e.Error()` through `go:pkg/web/form.Redirect`
  without a class check, so an unexpected failure reads as a form refusal
- Surfaces still deciding on an error: goproxmoxd's MCP `captureDetail` tests
  `proxmox.ErrNotAuthorized` and `proxmox.ErrTimeout`, and gochromed's and
  goladybirdd's classify transport, where the client should (`external-api.md`,
  Translate at the boundary); gobandd's REST `captureDetail` replaces every
  message but an `unexpected` one with a generic text, where the message is the
  error's own (`README.md`, Answering an error). Every other surface answers
  through `answer` and `answerMessage`
- gosourced's MCP handlers answer through its own `captureFail`, which answers
  by class and decides one case itself: a `load_failure` is answered quietly
  while the broken package is fresh and captured once nothing in it changed for
  `go:pkg/tool/gosourced/constant.LoadSettled`. The class table has no
  load-failure class, and a class's capture is fixed, so "quiet while edited
  toward, captured once settled" cannot be said there yet - that is what folding
  `captureFail` into `answer` waits on
- gocertificated's `policy.Validate` checks a caller's distinguished name with
  `PanicOnEmpty`, so a request leaving out a required field such as the country
  is a captured panic rather than a `validation` answer
- gosproutd's MCP checks a decision's understanding, looks up a seed by name
  and bounds a position before calling the service, and `Clear`,
  `SetPosition`, `Reorder` and `Seeds` return no error, so a store failure
  panics inside them - its B loop
- goansibled's `unit` package builds its fixture with `git init`, `clone` and
  `push` (`service_tester.NewFixture`), which crosses the line
  `test-placement.md` draws for `<path>/unit/`

## Untested

- The Jira client has no test seam: `jira.New` dials `User` and wants a
  trusted host, so no test outside the package builds one. Nothing proves a
  context reaches go-jira (both transports are proven:
  `TestCancelledCallerNeverReachesConfluence`,
  `TestCancelledCallerNeverReachesJira`), and nothing holds the locks on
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
- goaudit does not see a client built inside the `Mount` closure, or a
  worker `Close` unsafe twice
