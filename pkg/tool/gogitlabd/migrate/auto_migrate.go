package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/session_note"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/snapshot"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/model/subscription"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	dropCreateColumn(d)
	errors.Panic(
		d.AutoMigrate(
			subscription.Stub(),
			snapshot.Stub(),
			session_note.Stub(),
		),
	)
}
