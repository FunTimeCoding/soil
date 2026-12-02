package constant

var FixtureSchema = []string{
	"PRAGMA journal_mode = WAL",
	"CREATE TABLE owner (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL UNIQUE)",
	"CREATE TABLE pet (id INTEGER PRIMARY KEY, owner INTEGER REFERENCES owner(id), name TEXT DEFAULT 'unnamed', picture BLOB)",
	"CREATE INDEX pet_owner ON pet(owner)",
	"CREATE VIEW pet_name AS SELECT name FROM pet",
	"INSERT INTO owner (id, name) VALUES (1, 'alfa')",
	"INSERT INTO pet (owner, name, picture) VALUES (1, 'bravo', zeroblob(20000)), (1, 'charlie', NULL)",
}

var FixtureStaleLog = []string{
	"PRAGMA wal_autocheckpoint = 0",
	"WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 50) INSERT INTO pet (owner, name) SELECT 1, 'stale' || i FROM n",
}

const FixtureStoreExtension = ".sqlite"
