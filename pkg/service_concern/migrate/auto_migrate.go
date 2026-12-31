package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/service_concern/model/concern_start"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	errors.Panic(d.AutoMigrate(concern_start.Stub()))
}
