package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	schema.RenameColumns(
		d,
		subscription.Stub(),
		map[string]string{
			constant.OldLastEventTimeColumn: constant.LastEventTimeColumn,
		},
	)
	schema.DropColumns(
		d,
		constant.SubscriptionTable,
		constant.DroppedCreateColumn,
	)
}
