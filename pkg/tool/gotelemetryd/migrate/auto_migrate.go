package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/error_issue"
	"github.com/funtimecoding/soil/pkg/tool/gotelemetryd/model/usage_event"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameMomentColumns(d)
	errors.Panic(d.AutoMigrate(usage_event.Stub(), error_issue.Stub()))
}
