package constant

const (
	FixtureOldMemoryTable = `CREATE TABLE memory (
	identifier INTEGER PRIMARY KEY AUTOINCREMENT,
	content TEXT NOT NULL,
	description TEXT NOT NULL,
	type TEXT NOT NULL,
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	embedding BLOB,
	is_active INTEGER NOT NULL DEFAULT 1
)`
	FixtureOldMemoryRow = `INSERT INTO memory (content, description, type, created_at, updated_at)
VALUES ('alfa', 'bravo', 'charlie', '2026-01-02T03:04:05Z', '2026-01-03T03:04:05Z')`
	FixtureOldVersionTable = `CREATE TABLE memory_version (
	identifier INTEGER PRIMARY KEY AUTOINCREMENT,
	memory_identifier INTEGER NOT NULL REFERENCES memory(identifier),
	content TEXT NOT NULL,
	description TEXT NOT NULL,
	changed_at TEXT NOT NULL,
	change_type TEXT NOT NULL
)`
	FixtureOldVersionRow = `INSERT INTO memory_version (memory_identifier, content, description, changed_at, change_type)
VALUES (1, 'alfa', 'bravo', '2026-01-04T03:04:05Z', 'create')`
	FixtureOldRelationTable = `CREATE TABLE memory_relation (
	source_identifier INTEGER NOT NULL REFERENCES memory(identifier),
	target_identifier INTEGER NOT NULL REFERENCES memory(identifier),
	created_at TEXT NOT NULL,
	PRIMARY KEY (source_identifier, target_identifier)
)`
	FixtureOldImpressionTable = `CREATE TABLE impression (
	identifier INTEGER PRIMARY KEY AUTOINCREMENT,
	content TEXT NOT NULL,
	created_at TEXT NOT NULL
)`
	FixtureOldImpressionRow = `INSERT INTO impression (content, created_at)
VALUES ('delta', '2026-01-05T03:04:05Z')`
)
