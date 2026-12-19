package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gomaintlogd/store/entry"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/migrate"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	schema.RenameColumns(
		d,
		entry.Stub(),
		map[string]string{
			constant.UserColumn:          constant.ActorColumn,
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
	schema.DropColumns(d, constant.EntryTable, constant.DroppedUpdateColumn)
	errors.PanicOnError(d.AutoMigrate(entry.Stub()))
	errors.PanicOnError(
		d.Model(entry.Stub()).
			Where("actor_kind = '' AND actor <> ''").
			Update(constant.ActorKindColumn, webConstant.ActorKindSession).Error,
	)
	migrate.AutoMigrate(d)
}
