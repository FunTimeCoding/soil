package migrate

import (
	"github.com/funtimecoding/soil/pkg/relational/schema"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/power_state"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"gorm.io/gorm"
)

func renameMomentColumns(d *gorm.DB) {
	observe := map[string]string{
		constant.OldObserveTimeColumn: constant.ObserveTimeColumn,
	}

	for _, m := range []any{
		workload.Stub(),
		lease.Stub(),
		dependency.Stub(),
	} {
		schema.RenameColumns(d, m, observe)
	}

	schema.RenameColumns(
		d,
		power_state.Stub(),
		map[string]string{
			constant.OldObserveTimeColumn: constant.ObserveTimeColumn,
			constant.OldStartTimeColumn:   constant.StartTimeColumn,
		},
	)
}
