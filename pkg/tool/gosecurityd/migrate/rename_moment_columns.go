package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/flag"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/store/system"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	renames := map[string]string{
		constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		constant.OldUpdateTimeColumn: constant.UpdateTimeColumn,
	}
	schema.RenameColumns(d, flag.Stub(), renames)
	schema.RenameColumns(d, system.Stub(), renames)
}
