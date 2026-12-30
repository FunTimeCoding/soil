package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/record"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	errors.Panic(d.AutoMigrate(record.Stub(), authority_request.Stub()))
}
