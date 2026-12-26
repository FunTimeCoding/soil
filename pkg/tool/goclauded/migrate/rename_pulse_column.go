package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/pulse"
	"gorm.io/gorm"
)

func renamePulseColumn(d *gorm.DB) {
	schema.RenameColumns(
		d,
		pulse.Stub(),
		map[string]string{constant.OldSenderColumn: constant.SenderColumn},
	)
}
