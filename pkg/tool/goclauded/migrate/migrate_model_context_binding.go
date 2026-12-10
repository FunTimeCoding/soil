package migrate

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/lite"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"gorm.io/gorm"
)

func migrateModelContextBinding(d *gorm.DB) {
	if !lite.ColumnExists(
		d,
		constant.SessionTable,
		constant.ModelContextSessionColumn,
	) {
		return
	}

	errors.PanicOnError(
		d.Exec(
			fmt.Sprintf(
				"ALTER TABLE %s DROP COLUMN %s",
				constant.SessionTable,
				constant.ModelContextSessionColumn,
			),
		).Error,
	)
}
