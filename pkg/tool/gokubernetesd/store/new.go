package store

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/store/mute_rule"
	"gorm.io/gorm"
)

func New(d *gorm.DB) *Store {
	schema.RenameColumns(
		d,
		mute_rule.Stub(),
		map[string]string{
			constant.OldCreateTimeColumn: constant.CreateTimeColumn,
		},
	)
	errors.PanicOnError(d.AutoMigrate(mute_rule.Stub()))

	return &Store{database: d}
}
