package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite/connection"
	"github.com/funtimecoding/soil/pkg/tool/goqueryd/migrate"
	"testing"
)

func TestMigrationRenamesMomentColumnsKeepingValues(t *testing.T) {
	database := connection.NewMemory()
	defer errors.PanicClose(database)

	for _, s := range []string{
		`CREATE TABLE content (
			hash       TEXT PRIMARY KEY,
			body       TEXT NOT NULL,
			created_at TEXT NOT NULL
		)`,
		`CREATE TABLE document (
			identifier  INTEGER PRIMARY KEY AUTOINCREMENT,
			collection  TEXT NOT NULL,
			path        TEXT NOT NULL,
			title       TEXT NOT NULL,
			hash        TEXT NOT NULL REFERENCES content(hash),
			created_at  TEXT NOT NULL,
			modified_at TEXT NOT NULL,
			UNIQUE(collection, path)
		)`,
		`INSERT INTO content VALUES ('a', '# Alfa', 'first')`,
		`INSERT INTO document
			(collection, path, title, hash, created_at, modified_at)
			VALUES ('test', 'alfa.md', 'Alfa', 'a', 'second', 'third')`,
	} {
		_, e := database.Exec(s)
		errors.Panic(e)
	}

	migrate.AutoMigrate(t.Context(), database)
	var contentCreate string
	assert.NoError(
		t,
		database.QueryRow("SELECT create_time FROM content").Scan(
			&contentCreate,
		),
	)
	assert.String(t, "first", contentCreate)
	var documentCreate string
	var documentModify string
	assert.NoError(
		t,
		database.QueryRow(
			"SELECT create_time, modify_time FROM document",
		).Scan(&documentCreate, &documentModify),
	)
	assert.String(t, "second", documentCreate)
	assert.String(t, "third", documentModify)
	var former int
	assert.NoError(
		t,
		database.QueryRow(
			`SELECT COUNT(*) FROM pragma_table_info('document')
			WHERE name IN ('created_at', 'modified_at')`,
		).Scan(&former),
	)
	assert.Integer(t, 0, former)
}
