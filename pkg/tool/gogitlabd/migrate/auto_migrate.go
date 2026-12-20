package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	dropCreateColumn(d)
	errors.PanicOnError(d.AutoMigrate(subscription.Stub(), snapshot.Stub()))
}
