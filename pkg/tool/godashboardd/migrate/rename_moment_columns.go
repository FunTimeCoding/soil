package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godashboardd/model/click"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	schema.RenameColumns(
		d,
		click.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
	schema.RenameIndexes(
		d,
		click.Stub(),
		map[string]string{
			constant.OldClickCreateIndex: constant.ClickCreateIndex,
		},
	)
}
