package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/session"
	"gorm.io/gorm"
)

func renameTimeoutKindColumn(d *gorm.DB) {
	schema.RenameColumns(
		d,
		session.Stub(),
		map[string]string{
			constant.OldTimeoutKindColumn: constant.TimeoutKindColumn,
		},
	)
}
