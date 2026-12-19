package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"gorm.io/gorm"
	"log"
)

func migrateCompletionTime(d *gorm.DB) {
	if !lite.ColumnExists(
		d,
		constant.CompletionTable,
		constant.CompleteTimeColumn,
	) {
		return
	}

	result := d.Exec(
		`UPDATE completion SET complete_time = create_time
		WHERE complete_time IS NULL`,
	)

	if result.Error != nil || result.RowsAffected == 0 {
		return
	}

	log.Printf(
		"completion stamp migration: %d completions stamped from their creation time",
		result.RowsAffected,
	)
}
