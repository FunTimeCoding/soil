package migrate

import (
	"github.com/funtimecoding/soil/pkg/provision/constant"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"gorm.io/gorm"
)

func renameStartColumn(
	d *gorm.DB,
	tableName string,
) {
	schema.RenameColumns(
		d.Table(tableName),
		pause.Stub(),
		map[string]string{
			constant.FormerCreateTimeColumn: constant.StartColumn,
		},
	)
}
