package migrate

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
)

func migrateColumns(x context.Context, d *sql.DB) {
	renameMomentColumns(x, d)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		constant.MemoryName,
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.VersionTable,
		constant.MemoryName,
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.VersionTable,
		constant.Source,
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		"parent_identifier",
		"INTEGER REFERENCES memory(identifier)",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		constant.Scope,
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		"provenance_file",
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		"provenance_anchor",
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		"provenance_hash",
		"TEXT NOT NULL DEFAULT ''",
	)
	addColumnIfMissing(
		x,
		d,
		constant.MemoryTable,
		"ordinal",
		"INTEGER NOT NULL DEFAULT 0",
	)
	addColumnIfMissing(
		x,
		d,
		constant.RelationTable,
		constant.Type,
		"TEXT NOT NULL DEFAULT ''",
	)
}
