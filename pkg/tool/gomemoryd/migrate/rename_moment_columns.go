package migrate

import (
	"context"
	"database/sql"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/constant"
)

func renameMomentColumns(x context.Context, d *sql.DB) {
	for _, table := range []string{
		constant.MemoryTable,
		constant.RelationTable,
		constant.ImpressionTable,
	} {
		renameColumnIfPresent(
			x,
			d,
			table,
			constant.OldCreateTimeColumn,
			constant.CreateTimeColumn,
		)
	}

	renameColumnIfPresent(
		x,
		d,
		constant.MemoryTable,
		constant.OldUpdateTimeColumn,
		constant.UpdateTimeColumn,
	)
	renameColumnIfPresent(
		x,
		d,
		constant.VersionTable,
		constant.OldChangeTimeColumn,
		constant.ChangeTimeColumn,
	)
}
