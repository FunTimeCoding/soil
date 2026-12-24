package migrate

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"gorm.io/gorm"
)

func renameCreateTimeColumn(
	d *gorm.DB,
	tableName string,
) {
	schema.RenameColumns(
		d.Table(tableName),
		run.Stub(),
		map[string]string{
			constant.FormerCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
}
