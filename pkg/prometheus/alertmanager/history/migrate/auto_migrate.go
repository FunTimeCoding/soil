package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/prometheus/alertmanager/history/store/record"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	errors.Panic(d.AutoMigrate(record.Stub()))
}
