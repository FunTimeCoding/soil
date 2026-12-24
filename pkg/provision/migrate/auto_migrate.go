package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/model/run"
	"gorm.io/gorm"
)

func AutoMigrate(
	d *gorm.DB,
	tableName string,
) {
	renameCreateTimeColumn(d, tableName)
	errors.Panic(d.Table(tableName).AutoMigrate(run.Stub()))
}
