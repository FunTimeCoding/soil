package migrate

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/errors"
	"slices"
	"strings"
)

func AutoMigrate(
	x context.Context,
	d *sql.DB,
) {
	dropDocumentActive(x, d)
	renameMomentColumns(x, d)

	for _, s := range slices.Concat(documentStatements(), embeddingStatements()) {
		_, e := d.ExecContext(x, s)
		errors.Panic(e)
	}

	widenMetadataKey(x, d)
	_, e := d.ExecContext(
		x,
		"ALTER TABLE collection ADD COLUMN type TEXT NOT NULL DEFAULT 'filesystem'",
	)

	if e != nil && !strings.Contains(e.Error(), "duplicate column") {
		errors.Panic(e)
	}
}
