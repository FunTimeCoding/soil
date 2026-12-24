package migrate

import (
	"github.com/funtimecoding/soil/pkg/raid/model/raid"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goraidd/constant"
	"gorm.io/gorm"
)

func renameCreateTimeColumn(d *gorm.DB) {
	schema.RenameColumns(
		d,
		raid.Stub(),
		map[string]string{
			constant.FormerCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
}
