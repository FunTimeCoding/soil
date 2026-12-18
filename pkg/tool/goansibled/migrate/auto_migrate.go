package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/provision/migrate"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/constant"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/event_line"
	"github.com/funtimecoding/soil/pkg/tool/goansibled/model/task_result"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	migrate.AutoMigrate(d, constant.RunsTable)
	migrate.AutoMigratePause(d, constant.PauseTable)
	errors.PanicOnError(
		d.Table(constant.EventTable).AutoMigrate(event_line.Stub()),
	)
	errors.PanicOnError(
		d.Table(constant.TaskTable).AutoMigrate(task_result.Stub()),
	)
}
