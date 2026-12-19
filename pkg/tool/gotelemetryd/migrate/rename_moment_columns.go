package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	schema.RenameColumns(
		d,
		usage_event.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
	schema.RenameIndexes(
		d,
		usage_event.Stub(),
		map[string]string{
			constant.OldEventCreateIndex: constant.EventCreateIndex,
		},
	)
}
