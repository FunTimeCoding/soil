package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/event"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/mark"
	"github.com/funtimecoding/soil/pkg/tool/goflightd/model/snapshot"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	errors.Panic(d.AutoMigrate(event.Stub(), snapshot.Stub(), mark.Stub()))
}
