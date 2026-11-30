package schema

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/relational/constant"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func RenameSequences(
	d *gorm.DB,
	renames map[string]string,
) {
	if d.Name() != constant.PostgresDialectName {
		return
	}

	for from, to := range renames {
		var held int64
		errors.PanicOnError(
			d.Raw(constant.SequenceHeld, from).Scan(&held).Error,
		)

		if held > 0 {
			errors.PanicOnError(
				d.Exec(
					constant.RenameSequence,
					clause.Table{Name: from},
					clause.Table{Name: to},
				).Error,
			)
		}
	}
}
