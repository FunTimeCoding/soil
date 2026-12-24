package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/model/pause"
	"gorm.io/gorm"
)

func AutoMigratePause(
	d *gorm.DB,
	tableName string,
) {
	renameStartColumn(d, tableName)
	errors.Panic(d.Table(tableName).AutoMigrate(pause.Stub()))
}
