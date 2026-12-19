package constant

const (
	FixtureOldFlagTable = `CREATE TABLE security_flags (
	id integer PRIMARY KEY,
	subject text NOT NULL,
	created_at datetime NOT NULL,
	updated_at datetime NOT NULL
)`
	FixtureOldFlagRow = `INSERT INTO security_flags (id, subject, created_at, updated_at)
VALUES (1, 'CVE-2099-00001', '2026-01-02 03:04:05', '2026-01-03 03:04:05')`
	FixtureOldSystemTable = `CREATE TABLE security_systems (
	id integer PRIMARY KEY,
	name text NOT NULL,
	created_at datetime NOT NULL,
	updated_at datetime NOT NULL
)`
	FixtureOldSystemRow = `INSERT INTO security_systems (id, name, created_at, updated_at)
VALUES (1, 'alfa', '2026-01-02 03:04:05', '2026-01-03 03:04:05')`
)
