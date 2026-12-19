package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomonitord/store/claim"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	schema.DropColumns(d, constant.ClaimTable, constant.DroppedCreateColumn)
	errors.PanicOnError(d.AutoMigrate(claim.New("", "")))
}
