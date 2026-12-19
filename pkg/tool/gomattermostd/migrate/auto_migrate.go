package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gomattermostd/store/subscription"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameMomentColumns(d)
	errors.PanicOnError(d.AutoMigrate(subscription.Stub()))
}
