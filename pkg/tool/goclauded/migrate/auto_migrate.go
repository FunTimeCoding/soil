package migrate

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"gorm.io/gorm"
)

func AutoMigrate(d *gorm.DB) {
	renameMomentColumns(d)
	renameTimeoutKindColumn(d)
	renameMessageColumns(d)
	renamePulseColumn(d)
	migrateCruiseSetting(d)
	errors.Panic(d.AutoMigrate(Models()...))
	migrateCompletionTime(d)
	migrateModelContextBinding(d)

	if foreignKeysPrecondition(d) {
		migrateEventMetadataConstraint(d)
		migrateForeignKeys(d)
		errors.Panic(d.AutoMigrate(Models()...))
	}

	migrateLabelSet(d)
	migrateSummarySession(d)
}
