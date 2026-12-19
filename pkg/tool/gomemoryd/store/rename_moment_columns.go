package store

import (
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
)

func renameMomentColumns(d *sql.DB) {
	for _, table := range []string{
		constant.MemoryTable,
		constant.RelationTable,
		constant.ImpressionTable,
	} {
		renameColumnIfPresent(
			d,
			table,
			constant.OldCreateTimeColumn,
			constant.CreateTimeColumn,
		)
	}

	renameColumnIfPresent(
		d,
		constant.MemoryTable,
		constant.OldUpdateTimeColumn,
		constant.UpdateTimeColumn,
	)
	renameColumnIfPresent(
		d,
		constant.VersionTable,
		constant.OldChangeTimeColumn,
		constant.ChangeTimeColumn,
	)
}
