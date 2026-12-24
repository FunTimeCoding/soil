package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
	"gorm.io/gorm"
)

func renameCreateTimeColumn(d *gorm.DB) {
	schema.RenameColumns(
		d,
		whitelist_entry.Stub(),
		map[string]string{
			constant.FormerCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
}
