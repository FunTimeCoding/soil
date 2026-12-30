# Database

How daemons store data: sqlite by default, postgres when a locator is set,
chosen in one place so every daemon works with zero configuration.
Read it before opening a database, writing a store, or changing a schema.

## Where data lives

A daemon's data lives under `~/.local/share/<name>`, reached through
`system.StorageDirectory(home, name, create)` or the identity's
`StorageDirectory(home, create)` and `LitePath(home)` rather than paths joined
by hand. Pass `create` true only when you are about to write. The openers
create their own parent directory, so flag defaults and `--help` touch nothing
on disk.

## Opening

Only the `relational` packages call `gorm.Open` or `sql.Open`; everything else
goes through an opener, and the `restricted_call` analyzer holds that line.

| Opener | Opens |
|--------|-------|
| `lite.New` | sqlite for gorm |
| `connection.New` | sqlite for raw `go:database/sql` |
| `relational.NewMapper` | postgres for gorm |
| `lite.NewMemory`, `connection.NewMemory` | in-memory sqlite for tests |
| `connection.NewForeign` | another program's sqlite file, left as found |

Both sqlite paths use the pure-Go `glebarez/sqlite` driver
(`go:pkg/relational/lite/connection.New` carries its registration), because
`gorm.io/driver/sqlite` needs CGO and gobuild turns CGO off (`build.md`). A
store that speaks only gorm receives only a mapper.

## Choosing the backend

`relational.Open(l, locator, litePath)` picks postgres when the locator is
set and sqlite at the lite path otherwise, and panics when given neither. In
`main`, `a.Database()` registers `--postgres` (from `POSTGRES_LOCATOR`) and
`--lite` (from `LITE_PATH`, defaulting to the identity's lite path); a raw
sqlite store registers only `a.Lite()`. The daemon opens and migrates the
database, then hands `store.New(d)` to its services
(`pkg/tool/goflightd/daemon/new.go`):

```go
d := relational.Open(l, o.PostgresLocator, o.LitePath)
migrate.AutoMigrate(d.WithContext(x))
```

The openers log which backend they opened, so call sites don't.

`POSTGRES_LOCATOR` names one daemon's own database and is set per daemon from
its secret. It stays out of shell profiles and `.envrc`, because any
binary started from that shell would migrate the wrong database.

## Stores

The daemon opens the mapper, hands it to its stores and closes it with
`relational.CloseMapper`; stores borrow it and have no `Close`. Stores open
only through `pkg/relational` - `pkg/postgres` is the client for databases a
daemon inspects. There is one store per consistency boundary, and a
transaction stays within one store (`service-tool/daemon.md`, Stores).

A read that spans statements - a `Preload`, which reads each relation in its
own query, or several queries whose answers must agree - runs through
`go:pkg/relational.ReadSnapshot`, so a write committing between its statements
cannot pair a row with a relation that is gone. It is one read-only
transaction: `REPEATABLE READ` on Postgres, a deferred transaction under WAL on
SQLite, which the driver opens without the write lock
(`TestReadSnapshotMissesWriteBetweenItsStatements`).

A write transaction runs through `go:pkg/relational.WriteSerializable`, once,
at `SERIALIZABLE`: Postgres refuses a write that would have acted on a state a
concurrent write changed, and the refusal - a serialization failure or a
deadlock - comes back as `conflict`, which the surfaces answer as 409
(`TestWriteSerializableAnswersSerializationFailureAsConflict`). The store does
not retry: its closure is not the whole unit, the call that built its inputs
is, so a caller repeats the call. SQLite's immediate transactions already
serialize writes.

A transaction whose scope crosses calls - begun, written through and ended by
an outside library through a storage interface, or held open by a test - is a
`go:pkg/relational/manual_transaction.Transaction`: it begins at the database's
default isolation, and its `Commit` and `Rollback` report their errors as
`WriteSerializable` does (`go:pkg/relational.EndError`). goanalyze's
`restricted_call` keeps gorm's `Transaction`, `Begin`, `Commit` and `Rollback`
inside `pkg/relational`. A store over raw `database/sql` opens SQLite through
`pkg/relational/lite/connection`, where every transaction is serializable. A
`Preload` runs inside one of these transactions by the rule above; no check
holds it, since that would follow a handle through the helpers that build it.

A write reads its arguments and never writes into them: it builds its rows from
copies inside the transaction and returns what it stored, so a rolled-back
write leaves the caller holding exactly what it passed in, never a key of a row
that was never committed (`TestPutSystemLeavesArgumentsUntouched`). A check
that guards a write - a name not yet taken - runs inside the same transaction.

The daemon's `<path>/migrate/` package has a single `AutoMigrate(d *gorm.DB)`
that runs before the stores are built, so schema history stays out of the
store. Tests build the same way on `lite.NewMemory()` (`testing/README.md`).

A store looks up one row with `go:pkg/relational.FetchOne`, which answers a
miss as `not_found` with the kind and identifier it is given. The store builds
the query and passes in the record to fill. From
`pkg/tool/gosecurityd/store/system.go`:

```go
var result system.System

if e := relational.FetchOne(
	s.database.WithContext(x).Where(map[string]any{"name": name}),
	&result,
	constant.SystemKind,
	name,
); e != nil {
	return nil, e
}
```

Where absence is a normal answer rather than a miss, such as an upsert deciding
between insert and update, `go:pkg/relational.FindOne` reports whether the row
was found instead.

gorm's `First` and `Take` log every miss, and `First` also orders by key
unasked, so lookups go through these two instead. A lookup whose condition can
match several rows orders explicitly.

## Time in sqlite

Hand a store a `time.Time`, not formatted text. The sqlite openers store every
bound time in UTC and read it back in `time.Local`, as pgx does with postgres;
a string passes through unconverted and sorts wrongly against the rest. Output
that must not depend on the reader's zone, such as an API field or a hash
input, formats with `.UTC()`.

A date filter keeps `from` inclusive and `to` exclusive, which midnight bounds
give. An aggregate over a time column, such as `MAX`, comes back as text that
won't scan into `time.Time`, so read the newest row's column instead.

## Changing the schema

A migration is never a reason to keep a worse name; this section is how a
rename is paid for.

`AutoMigrate` adds columns but doesn't rename or drop them, so a changed
`column:` tag creates a new empty column and leaves the data in the old one -
silently, until reads come back empty. To rename a field, rename the Go field
and keep the column tag. To rename the column itself, use
`go:pkg/relational/schema` in the same change.

`schema` has `RenameColumns`, `RenameTable`, `RenameIndexes`, `RenameSequences`,
`DropColumns` and `DropTable`. A table rename renames the table alone: its
indexes - gorm's `idx_<table>_<column>`, the `_pkey` index - and on postgres its
`<table>_<column>_seq` sequence keep the old table's name, so `RenameIndexes`
and `RenameSequences` follow it in the same change
(`go:pkg/relational/schema.RenameTable`). Each call runs on every start
before its model's `AutoMigrate`, does nothing once applied, and panics rather
than rename onto a name that already exists. Remove the call once every deployed
store has migrated. Moving data - a backfill, a split table - is the daemon's
own code.

An upsert with `clause.OnConflict` lists every payload column in `DoUpdates`;
a column missing there is written on the first insert and never updated after.
From `pkg/web/authorization/known_user/store/record.go`, where the subject is
the conflict and the name and last visit are the payload:

```go
return s.mapper.WithContext(x).Clauses(
	clause.OnConflict{
		Columns: []clause.Column{{Name: constant.KnownUserSubjectColumn}},
		DoUpdates: clause.AssignmentColumns(
			[]string{
				constant.KnownUserNameColumn,
				constant.KnownUserLastVisitColumn,
			},
		),
	},
).Create(user.New(u.Subject, u.Name, time.Now())).Error
```

Test an upsert by saving twice with a changed value.

A schema change on a deployed postgres database needs the pod cycled, since a
binary whose model still names a dropped column fails.

## Changing what a column means

A column that changes meaning - a name becoming a session identifier, a
boolean becoming a timestamp - still type-checks while every producer writes
the old meaning, so it fails on the first write in production. Change it in
three steps, each leaving a runnable daemon:

1. Add the new column beside the old one, nullable, and backfill it on every
   start while any row is unconverted.
2. Write both columns and read the new one, falling back to the old for rows
   the backfill missed. The fallback is the half that gets forgotten, because
   a query returning no rows looks like there are none.
3. Make it non-null, add the constraint, and drop the old column.

Each step checks for the column it expects with `lite.ColumnExists`, so a
restart can't repeat it. The constraint step takes its own precondition rather
than joining one that is all-or-nothing across other tables, because
operators upgrade on their own schedule. When the old column gated an action -
consumed, delivered - backfill before reading the new one, or every unconverted
row fires the action again.
