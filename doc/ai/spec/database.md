# Database

Convention for service persistence: sqlite by default, postgres by
locator, the choice made in one place and announced in the log. A
service binary always has a working zero-config database; deployments
opt into postgres explicitly.

## Storage Location

Service data lives at the identity-derived path. Never hand-join
`~/.local/share` segments.

- `system.StorageDirectory(name, create)` - `~/.local/share/<name>`;
  pass `create` true only with write intent
- `constant.Identity.StorageDirectory(create)` - the same, from the
  tool's identity
- `constant.Identity.LitePath()` - `~/.local/share/<name>/<name>.sqlite`

Path derivation is pure - directories come into existence where
writing starts: the database openers (`lite.New` and the raw-sql
store constructors) create the parent of their path, so flag
defaults and `--help` never touch the filesystem, and a custom
`--lite` path gets its directory for free.

## Driver Rule

Enforced by the goanalyze `restricted_call` analyzer: `gorm.Open`,
`sql.Open` and `sql.OpenDB` may only be called in the `relational`
packages - services and tests go through the openers below.

One sqlite driver per access style, both pure Go:

- gorm stores use `glebarez/sqlite` through `relational/lite` - never
  `gorm.io/driver/sqlite`, which wraps the CGO driver and breaks under
  cross-compilation (gobuild builds with CGO disabled)
- raw `go:database/sql` stores open through
  `go:pkg/relational/lite/connection.New`, which carries the glebarez driver
  registration

## Openers

Seven constructors, each returning what its consumer actually uses:

- `lite.New(l, path) *gorm.DB` - sqlite; logs the backend; WAL and
  foreign_keys arrive as DSN `_pragma` parameters, so every pooled
  connection gets them (an `Exec` would only reach one)
- `connection.New(l, path) *sql.DB` - the raw twin of `lite.New` for
  stores that speak `go:database/sql` directly; logs; same DSN parameters
- `connection.NewMemory() *sql.DB` - in-memory for raw-store tests;
  a named shared-cache database, because raw query-while-iterating
  patterns deadlock on a pinned single connection and a plain
  `:memory:` is one database per pooled connection
- `connection.NewForeign(path) *sql.DB` - another program's sqlite file,
  left as found: no backend log, no directory created, no pragma but a busy
  timeout, and none of the rewriting `connection.New` does on a first open;
  `mode=rw`, so a missing file is refused rather than created
- `lite.NewMemory() *gorm.DB` - in-memory sqlite for tests;
  `foreign_keys = ON`, pool pinned to one connection (a pooled second
  connection would open its own empty database), no WAL
- `relational.NewMapper(l, locator) *gorm.DB` - postgres, mapper
  only; logs; the postgres twin of `lite.New`. The underlying
  `go:database/sql` pool is bounded (10 open, 5 idle) - bursts queue
  for a connection instead of exhausting the server's slots
- `relational.New(locator) *Database` - the full object: pgx pool,
  `go:database/sql`, mapper. For provisioning tools and services that
  query outside gorm; silent - a service using it as its store logs
  `relational.PostgresMessage` itself (one private consumer is the current case)

A service that only speaks gorm receives only a mapper. Switching it
to the full `Database` later is a one-line change at its edge.

## Time

Every sqlite opener connects through `go:pkg/relational/lite/zone`, so
times are universal in storage and local in memory:

- a `time.Time` bound to a statement - a model field, a `Where` value,
  a raw `Exec` argument - is converted to UTC before the driver writes
  it. The driver stores offset text and comparisons are string
  comparisons, so mixed offsets sort wrongly: across the autumn
  transition one wall-clock hour repeats under two offsets
- a time read back arrives in `time.Local`, the way pgx delivers
  postgres `timestamptz`
- `connection.New`, and through it `lite.New`, rewrites offset text left
  by older binaries once per database, then records
  `lite_universal_time` so later starts skip the scan. The memory
  openers skip it - a fresh database holds nothing to rewrite

Hand a store `time.Time`, never preformatted text - a string passes
the conversion untouched. Output that must not depend on the reader's
zone - an API field, a hash input - converts explicitly with
`.UTC().Format(...)`, because reads arrive local.

A date-only filter bound keeps its semantics as a time: `from` includes
its day and `to` excludes it, which midnight reproduces. An aggregate over
a time column has no declared type, so sqlite answers it as text that
will not scan into `time.Time`; read the newest row's typed column
instead.

## Postgres Query Mode

Both postgres openers force pgx to `QueryExecModeExec`: every query
runs as a one-shot extended-protocol call, parameters still bound
server-side, but never cached as a named prepared statement on the
connection.

The pgx default (`cache_statement`) freezes each query's result
shape into the connection it ran on. Any live `ALTER TABLE` then
breaks every cached plan on that table with `cached plan must not
change result type` (SQLSTATE 0A000) - and because gorm selects
`*`, any column drop qualifies. The error fires once per cached
statement per connection, then heals - which means an idle pooled
connection can ambush a caller hours after the schema change. Exec
mode caches no plan to ambush anyone, and at fleet traffic its
per-query parse cost is unmeasurable.

Exec mode does not make live schema changes safe: a binary whose
model still references a dropped column fails regardless of query
mode. Cycle the pod when altering a deployed schema.

## Selection

`relational.Open(l, locator, litePath) *gorm.DB` encodes the rule:
postgres when the locator is set, else sqlite at the lite path, panic
when neither. The openers themselves log the backend (`database:
postgres` or `database: sqlite`) - the witness line is emitted where
the connection is born, never maintained by hand at call sites. The
log is the witness when a deployment forgets its locator.

Wiring in `main()` - `a.Database()` registers `--lite` (chain:
`LITE_PATH` env > `Identity.LitePath()`) and `--postgres` (chain:
`POSTGRES_LOCATOR` env > empty):

```go
a.Database()
a.Parse()
o := option.New()
o.PostgresLocator = a.GetString(argument.Postgres)
o.LitePath = a.GetString(argument.Lite)
```

And in the daemon's `service.New(o, l)`:

```go
m := relational.Open(l, o.PostgresLocator, o.LitePath)
migrate.AutoMigrate(m)
s := store.New(m)
```

Every gorm-backed service is dual-backend through this wiring -
deployments choose postgres by setting the locator in their
environment Secret, everything else lands on the lite default and says so in
the log. Raw-sql sqlite stores (gomemoryd, goqueryd) register only
`a.Lite()` and emit the same log line via `relational.LiteMessage`.
The line states the backend class and nothing more - the path and
locator are environment configuration, not log content. The memory
openers are silent - test noise is not essential logging.

## Store Shape

Backend resolution happens at the edge; the store is backend-agnostic and takes
the mapper it is given. Our stores open only through `pkg/relational`;
`pkg/postgres` is the client for postgres instances a daemon inspects, never a
second way to open a store. Whoever opens the mapper - the daemon - closes it
with `relational.CloseMapper`; each store borrows it and has no `Close`. A
daemon whose tables must commit together in some places and never in others has
one store per consistency boundary, and a transaction never spans two
(`service-tool/daemon.md`, Stores). Migration lives beside them, in the daemon's
`<path>/migrate/` package: one `AutoMigrate(d *gorm.DB)` that the daemon calls
before building its stores, so schema history - renames, drops, backfills -
stays out of the store:

```go
func AutoMigrate(d *gorm.DB) {
    errors.PanicOnError(d.AutoMigrate(click.New()))
}
```

A lookup of one row goes through `go:pkg/relational.FindOne`, which reports
whether a row was found, or `go:pkg/relational.FetchOne`, which answers a
missing row as `not_found` - the store builds the query and passes in the
record its constructor made:

```go
result := host.New()
e := relational.FetchOne(
    s.mapper.Where("name = ?", name),
    result,
    constant.HostKind,
    name,
)
```

Never `First` or `Take`: they answer a miss with `gorm.ErrRecordNotFound`,
which gorm's logger prints on every miss, and `First` orders by primary key
unasked - a lookup whose condition can match several rows orders explicitly.

Tests migrate and build the same way, in memory, as `testing/README.md` sets
out:

```go
m := lite.NewMemory()
migrate.AutoMigrate(m)
s := store.New(m)
```

## Migrations

A migration is never a reason to keep a worse name; this section is how the
rename is paid for.

`AutoMigrate` adds columns and never renames or drops them. A changed
`column:` tag therefore creates a fresh empty column and leaves the data
in the old one, silently, until reads come back empty. When a rename
reaches a model's field, rename the Go field and keep the column tag;
when the column itself has to change, rename it in the same change as the
tag.

Schema changes go through `go:pkg/relational/schema`: `RenameColumns`,
`RenameTable`, `RenameIndexes`, `RenameSequences`, `DropColumns` and
`DropTable`. A table rename leaves gorm's `idx_<table>_<column>` indexes under
the old table's name, and AutoMigrate then builds the new names beside them, so
the indexes are renamed in the same step. On Postgres it also leaves the
`<table>_pkey` index and the `<table>_<column>_seq` sequence behind an
auto-increment key; `RenameIndexes` takes the first and `RenameSequences`, which
passes over any other dialect, the second. Each acts only while there
is something to act on, so it runs on every start and passes over a store
that is already migrated, and each fails loudly - a rename onto a name that
already exists panics rather than leaving the data behind. A rename runs
before the `AutoMigrate` of its model; after it, the new name already
exists as a fresh empty column. Moving data - a backfill, a split table -
stays the daemon's own code. Once every store a daemon runs against is
migrated, the call can go.

An upsert through `clause.OnConflict` writes from two lists, and only one
of them is the struct: identity columns go in `Columns`, and every
payload column must also be listed in `DoUpdates`. A column missing
there is written on the first insert and never again, while the rest of
the row keeps refreshing around it. Test an upsert by saving twice with
a changed value and asserting the second one wins.

## Changing what a column means

A column changing its meaning - a name becoming a session identifier, a
boolean becoming a timestamp - type-checks while every producer still writes
the old meaning, so it fails on the first write in production, or the first
constraint. It goes expand and contract, three steps that each leave a
runnable daemon:

1. Add the new column beside the old, nullable, and backfill it. No
   constraint, no producer changes. The backfill re-runs on every start while
   any row is unconverted, so a database that sat on an older binary heals.
2. Write both columns, and read either - the new key, falling back to the old
   for a row the backfill did not reach. The dual write protects an older
   binary reading new rows; the fallback protects the new binary reading old
   ones, and is the half more easily forgotten, because a query returning no
   rows looks like having none.
3. Make it non-null, add the constraint, drop the old column.

Where the old column gated an action - consumed, delivered, processed - the
backfill is a prerequisite: an unbackfilled row reads as not yet done, and the
action fires again. Each step gates on the column it expects
(`lite.ColumnExists`) so a restart cannot re-run it, and the constraint step
takes its own precondition rather than joining one that is all-or-nothing
across other tables. This matters wherever operators upgrade on their own
schedule: an intermediate binary against an intermediate schema is a state
someone will be in.

## Deployment

`POSTGRES_LOCATOR` is set per service, as a sealed secret mounted via
`envFrom`, pointing at that service's own database. The env name is
generic but the value is service-specific - a DSN with a database name
in it - so it must never be exported globally (shell profiles, .envrc):
any dual-backend binary launched from that shell would connect to the
wrong service's database and run its AutoMigrate there.
