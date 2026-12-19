package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"gorm.io/gorm"
)

func dropCreateColumn(d *gorm.DB) {
	schema.DropColumns(
		d,
		constant.SubscriptionTable,
		constant.DroppedCreateColumn,
	)
}
