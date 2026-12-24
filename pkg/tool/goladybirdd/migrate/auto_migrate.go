package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/model/whitelist_entry"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameCreateTimeColumn(d)
	errors.Panic(d.AutoMigrate(whitelist_entry.Stub()))
}
