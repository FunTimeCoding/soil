package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/model/unreconciled_application"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	schema.RenameColumns(
		d,
		mute_rule.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
	errors.Panic(
		d.AutoMigrate(mute_rule.Stub(), unreconciled_application.Stub()),
	)
}
