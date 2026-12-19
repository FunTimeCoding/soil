package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/web/authorization/known_user/model/user"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	schema.RenameColumns(
		d,
		user.Stub(),
		map[string]string{
			constant.OldKnownUserLastVisitColumn: constant.KnownUserLastVisitColumn,
		},
	)
	errors.PanicOnError(d.AutoMigrate(user.Stub()))
}
